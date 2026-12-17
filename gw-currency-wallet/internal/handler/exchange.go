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
	FromCurrency string          `json:"from_currency" binding:"required" enums:"USD,RUB,EUR" example:"USD"`
	ToCurrency   string          `json:"to_currency" binding:"required" enums:"USD,RUB,EUR" example:"EUR"`
	Amount       decimal.Decimal `json:"amount" swaggertype:"number" example:"100"`
}

// getRates godoc
//
//	@Summary		Актуальные курсы валют
//	@Description	Всегда идёт в gw-exchanger и обновляет кэш. Курсы — к USD.
//	@Tags			exchange
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	ratesResponse
//	@Failure		401	{object}	errorResponse
//	@Failure		500	{object}	errorResponse	"Не удалось получить курсы"
//	@Router			/exchange/rates [get]
func (h *Handler) getRates(c *gin.Context) {
	rates, err := h.exchange.GetRates(c.Request.Context())
	if err != nil {
		h.log.Error("get rates failed", slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve exchange rates"})
		return
	}

	c.JSON(http.StatusOK, ratesResponse{Rates: toFloatMap(rates)})

}

// exchangeCurrency godoc
//
//	@Summary		Обмен валют
//	@Description	Курс берётся из кэша (TTL), при промахе — из gw-exchanger.
//	@Tags			exchange
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		exchangeRequest	true	"Откуда, куда и сколько"
//	@Success		200		{object}	exchangeResponse
//	@Failure		400		{object}	errorResponse	"Недостаточно средств или неверные валюты"
//	@Failure		401		{object}	errorResponse
//	@Failure		503		{object}	errorResponse	"Курсы недоступны"
//	@Failure		500		{object}	errorResponse
//	@Router			/exchange [post]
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
	c.JSON(http.StatusOK, exchangeResponse{
		Message:         "Exchange successful",
		ExchangedAmount: res.ExchangedAmount.InexactFloat64(),
		NewBalance: toFloatMap(map[string]decimal.Decimal{
			req.FromCurrency: res.NewBalance[req.FromCurrency],
			req.ToCurrency:   res.NewBalance[req.ToCurrency],
		}),
	})
}
