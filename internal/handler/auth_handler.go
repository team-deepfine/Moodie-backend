package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"moodie-backend/internal/dto"
	"moodie-backend/internal/service"
	"moodie-backend/pkg/response"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) AppleSignIn(c *gin.Context) {
	var req dto.AppleSignInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "identity_token은 필수입니다.")
		return
	}

	// TODO: Verify Apple Identity Token via JWKS
	// For now, use the token as provider ID (will be replaced with actual verification)
	providerID := req.IdentityToken

	accessToken, refreshToken, isNewUser, err := h.authService.AppleSignIn(c.Request.Context(), providerID, nil)
	if err != nil {
		status, errResp := mapError(err)
		response.Error(c, status, errResp.Code, errResp.Message)
		return
	}

	response.Success(c, http.StatusOK, dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		IsNewUser:    isNewUser,
	})
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "refresh_token은 필수입니다.")
		return
	}

	accessToken, refreshToken, err := h.authService.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		status, errResp := mapError(err)
		response.Error(c, status, errResp.Code, errResp.Message)
		return
	}

	response.Success(c, http.StatusOK, dto.RefreshTokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}
