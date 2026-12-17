package handler

import (
	"github.com/gin-gonic/gin"
)

func (h *Handler) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), h.requestLogger())

	api := r.Group("/api/v1")
	api.POST("/register", h.register)
	api.POST("/login", h.login)

	protected := api.Group("")
	protected.Use(h.authMiddleware())
	protected.GET("/balance", h.getBalance)
	protected.POST("/wallet/deposit", h.deposit)
	protected.POST("/wallet/withdraw", h.withdraw)
	protected.GET("/exchange/rates", h.getRates)
	protected.POST("/exchange", h.exchangeCurrency)
	return r
}
