package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Polikarpov00/gw-currency-wallet/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type exchangeRequest struct {
	FromCurrency string          `json:"from_currency" binding:"required"`
	ToCurrency   string          `json:"to_currency" binding:"required"`
	Amount       decimal.Decimal `json:"amount"`
}

func (h *Handler) getRates(c *gin.Context) {
	rates, err := h.exchange.GetRates(c.Request.Context())
	if err != nil {
		h.log.Error("get rates failed", slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve exchange rates"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"rates": toFloatMap(rates)})
}

func (h *Handler) exchangeCurrency(c *gin.Context) {
	userID := c.GetInt64(ctxUserID)

	var req exchangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Debug("exchange: bad request", slog.Any("error", err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient funds or invalid currencies"})
		return
	}

	res, err := h.exchange.Exchange(c.Request.Context(), userID, req.FromCurrency, req.ToCurrency, req.Amount)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInsufficientFunds),
			errors.Is(err, service.ErrInvalidAmount),
			errors.Is(err, service.ErrInvalidCurrency):
			c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient funds or invalid currencies"})
		case errors.Is(err, service.ErrRatesUnavailable):
			h.log.Error("exchange: rates unavailable", slog.Int64("user_id", userID), slog.Any("error", err))
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Failed to retrieve exchange rates"})
		default:
			h.log.Error("exchange failed", slog.Int64("user_id", userID), slog.Any("error", err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		}
		return
	}

	h.log.Info("exchange",
		slog.Int64("user_id", userID),
		slog.String("from", req.FromCurrency),
		slog.String("to", req.ToCurrency),
		slog.String("amount", req.Amount.StringFixed(2)),
		slog.String("exchanged", res.ExchangedAmount.StringFixed(2)),
	)
	c.JSON(http.StatusOK, gin.H{
		"message":          "Exchange successful",
		"exchanged_amount": res.ExchangedAmount.InexactFloat64(),
		"new_balance": toFloatMap(map[string]decimal.Decimal{
			req.FromCurrency: res.NewBalance[req.FromCurrency],
			req.ToCurrency:   res.NewBalance[req.ToCurrency],
		}),
	})
}
