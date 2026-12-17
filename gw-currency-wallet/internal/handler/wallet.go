package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Polikarpov00/gw-currency-wallet/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type operationRequest struct {
	Amount   decimal.Decimal `json:"amount" swaggertype:"number" example:"100.5"`
	Currency string          `json:"currency" binding:"required" enums:"USD,RUB,EUR" example:"USD"`
}

// getBalance godoc
//
//	@Summary	Баланс по всем валютам
//	@Tags		wallet
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	balanceResponse
//	@Failure	401	{object}	errorResponse
//	@Failure	500	{object}	errorResponse
//	@Router		/balance [get]
func (h *Handler) getBalance(c *gin.Context) {
	userID := c.GetInt64(ctxUserID)

	balances, err := h.wallet.GetBalances(c.Request.Context(), userID)
	if err != nil {
		h.log.Error("get balance failed", slog.Int64("user_id", userID), slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, balanceResponse{Balance: toFloatMap(balances)})
}

// deposit godoc
//
//	@Summary	Пополнение счёта
//	@Tags		wallet
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		request	body		operationRequest	true	"Сумма (> 0, до 2 знаков) и валюта"
//	@Success	200		{object}	operationResponse
//	@Failure	400		{object}	errorResponse	"Неверная сумма или валюта"
//	@Failure	401		{object}	errorResponse
//	@Failure	500		{object}	errorResponse
//	@Router		/wallet/deposit [post]
func (h *Handler) deposit(c *gin.Context) {
	userID := c.GetInt64(ctxUserID)

	var req operationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Debug("deposit: bad request", slog.Any("error", err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid amount or currency"})
		return
	}

	balances, err := h.wallet.Deposit(c.Request.Context(), userID, req.Currency, req.Amount)
	if err != nil {
		if errors.Is(err, service.ErrInvalidAmount) || errors.Is(err, service.ErrInvalidCurrency) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid amount or currency"})
			return
		}
		h.log.Error("deposit failed", slog.Int64("user_id", userID), slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	h.log.Info("deposit",
		slog.Int64("user_id", userID),
		slog.String("currency", req.Currency),
		slog.String("amount", req.Amount.StringFixed(2)),
	)
	c.JSON(http.StatusOK, operationResponse{
		Message:    "Account topped up successfully",
		NewBalance: toFloatMap(balances),
	})
}

// withdraw godoc
//
//	@Summary	Вывод средств
//	@Tags		wallet
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		request	body		operationRequest	true	"Сумма (> 0, до 2 знаков) и валюта"
//	@Success	200		{object}	operationResponse
//	@Failure	400		{object}	errorResponse	"Недостаточно средств или неверная сумма"
//	@Failure	401		{object}	errorResponse
//	@Failure	500		{object}	errorResponse
//	@Router		/wallet/withdraw [post]
func (h *Handler) withdraw(c *gin.Context) {
	userID := c.GetInt64(ctxUserID)

	var req operationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Debug("withdraw: bad request", slog.Any("error", err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient funds or invalid amount"})
		return
	}

	balances, err := h.wallet.Withdraw(c.Request.Context(), userID, req.Currency, req.Amount)
	if err != nil {
		if errors.Is(err, service.ErrInsufficientFunds) ||
			errors.Is(err, service.ErrInvalidAmount) ||
			errors.Is(err, service.ErrInvalidCurrency) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient funds or invalid amount"})
			return
		}
		h.log.Error("withdraw failed", slog.Int64("user_id", userID), slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	h.log.Info("withdraw",
		slog.Int64("user_id", userID),
		slog.String("currency", req.Currency),
		slog.String("amount", req.Amount.StringFixed(2)),
	)
	c.JSON(http.StatusOK, operationResponse{
		Message:    "Withdrawal successful",
		NewBalance: toFloatMap(balances),
	})
}

func toFloatMap(m map[string]decimal.Decimal) map[string]float64 {
	out := make(map[string]float64, len(m))
	for k, v := range m {
		out[k] = v.InexactFloat64()
	}
	return out
}
