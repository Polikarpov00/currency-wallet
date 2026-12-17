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
	Amount   decimal.Decimal `json:"amount"`
	Currency string          `json:"currency" binding:"required"`
}

func (h *Handler) getBalance(c *gin.Context) {
	userID := c.GetInt64(ctxUserID)

	balances, err := h.wallet.GetBalances(c.Request.Context(), userID)
	if err != nil {
		h.log.Error("get balance failed", slog.Int64("user_id", userID), slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"balance": toFloatMap(balances)})
}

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
	c.JSON(http.StatusOK, gin.H{
		"message":     "Account topped up successfully",
		"new_balance": toFloatMap(balances),
	})
}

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
	c.JSON(http.StatusOK, gin.H{
		"message":     "Withdrawal successful",
		"new_balance": toFloatMap(balances),
	})
}

func toFloatMap(m map[string]decimal.Decimal) map[string]float64 {
	out := make(map[string]float64, len(m))
	for k, v := range m {
		out[k] = v.InexactFloat64()
	}
	return out
}
