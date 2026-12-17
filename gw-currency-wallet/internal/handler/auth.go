package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Polikarpov00/gw-currency-wallet/internal/service"
	"github.com/gin-gonic/gin"
)

type registerRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50" example:"bob"`
	Password string `json:"password" binding:"required,min=6,max=72" example:"secret123"` // 72 байта — предел bcrypt
	Email    string `json:"email" binding:"required,email,max=254" example:"bob@example.com"`
}

type loginRequest struct {
	Username string `json:"username" binding:"required" example:"bob"`
	Password string `json:"password" binding:"required" example:"secret123"`
}

// register godoc
//
//	@Summary	Регистрация пользователя
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		request	body		registerRequest	true	"Данные нового пользователя"
//	@Success	201		{object}	messageResponse
//	@Failure	400		{object}	errorResponse	"Невалидное тело или пользователь уже существует"
//	@Failure	500		{object}	errorResponse
//	@Router		/register [post]
func (h *Handler) register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Debug("register: bad request", slog.Any("error", err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	err := h.auth.Register(c.Request.Context(), req.Username, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrUserExists) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Username or email already exists"})
			return
		}
		h.log.Error("register failed", slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	h.log.Info("user registered", slog.String("username", req.Username))
	c.JSON(http.StatusCreated, messageResponse{Message: "User registered successfully"})
}

// login godoc
//
//	@Summary	Вход, выдача JWT
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		request	body		loginRequest	true	"Логин и пароль"
//	@Success	200		{object}	tokenResponse
//	@Failure	400		{object}	errorResponse
//	@Failure	401		{object}	errorResponse	"Неверный логин или пароль"
//	@Failure	500		{object}	errorResponse
//	@Router		/login [post]
func (h *Handler) login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Debug("login: bad request", slog.Any("error", err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	token, err := h.auth.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
			return
		}
		h.log.Error("login failed", slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, tokenResponse{Token: token})
}
