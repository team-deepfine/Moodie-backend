package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"moodie-backend/internal/dto"
	"moodie-backend/internal/service"
	"moodie-backend/pkg/response"
)

type TagHandler struct {
	tagService service.TagService
}

func NewTagHandler(tagService service.TagService) *TagHandler {
	return &TagHandler{tagService: tagService}
}

func (h *TagHandler) List(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	tags, err := h.tagService.List(c.Request.Context(), userID)
	if err != nil {
		status, errResp := mapError(err)
		response.Error(c, status, errResp.Code, errResp.Message)
		return
	}

	var items []dto.TagResponse
	for _, t := range tags {
		items = append(items, dto.TagResponse{
			ID:        t.ID.String(),
			Name:      t.Name,
			IsDefault: t.IsDefault,
		})
	}
	if items == nil {
		items = []dto.TagResponse{}
	}

	response.Success(c, http.StatusOK, items)
}

func (h *TagHandler) Create(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	var req dto.CreateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "태그 이름을 입력해주세요.")
		return
	}

	tag, err := h.tagService.Create(c.Request.Context(), userID, req.Name)
	if err != nil {
		status, errResp := mapError(err)
		response.Error(c, status, errResp.Code, errResp.Message)
		return
	}

	response.Success(c, http.StatusCreated, dto.TagResponse{
		ID:        tag.ID.String(),
		Name:      tag.Name,
		IsDefault: tag.IsDefault,
	})
}
