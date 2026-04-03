package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"moodie-backend/internal/dto"
	"moodie-backend/internal/service"
	"moodie-backend/pkg/response"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) CheckNickname(c *gin.Context) {
	nickname := c.Query("nickname")
	if nickname == "" {
		response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "닉네임을 입력해주세요.")
		return
	}

	available, err := h.userService.CheckNickname(c.Request.Context(), nickname)
	if err != nil {
		status, errResp := mapError(err)
		response.Error(c, status, errResp.Code, errResp.Message)
		return
	}

	response.Success(c, http.StatusOK, dto.CheckNicknameResponse{Available: available})
}

func (h *UserHandler) RandomNickname(c *gin.Context) {
	nickname, err := h.userService.RandomNickname(c.Request.Context())
	if err != nil {
		status, errResp := mapError(err)
		response.Error(c, status, errResp.Code, errResp.Message)
		return
	}

	response.Success(c, http.StatusOK, dto.RandomNicknameResponse{Nickname: nickname})
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "잘못된 요청입니다.")
		return
	}

	user, err := h.userService.UpdateProfile(c.Request.Context(), userID, req.Nickname, req.ProfileImageURL, req.PreferredLanguage)
	if err != nil {
		status, errResp := mapError(err)
		response.Error(c, status, errResp.Code, errResp.Message)
		return
	}

	response.Success(c, http.StatusOK, dto.UserResponse{
		ID:                user.ID.String(),
		Nickname:          user.Nickname,
		ProfileImageURL:   user.ProfileImageURL,
		Timezone:          user.Timezone,
		PreferredLanguage: user.PreferredLanguage,
	})
}

func (h *UserHandler) UpdateNotificationSettings(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	var req dto.UpdateNotificationSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "잘못된 요청입니다.")
		return
	}

	_, err := h.userService.UpdateNotificationSettings(c.Request.Context(), userID, req.NotificationTime, req.NotificationEnabled, req.DeviceToken)
	if err != nil {
		status, errResp := mapError(err)
		response.Error(c, status, errResp.Code, errResp.Message)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "설정이 업데이트되었습니다."})
}
