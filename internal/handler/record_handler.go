package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"moodie-backend/internal/dto"
	"moodie-backend/internal/model"
	"moodie-backend/internal/service"
	"moodie-backend/pkg/response"
)

type RecordHandler struct {
	recordService service.RecordService
}

func NewRecordHandler(recordService service.RecordService) *RecordHandler {
	return &RecordHandler{recordService: recordService}
}

func (h *RecordHandler) Create(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	var req dto.CreateRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "잘못된 요청입니다.")
		return
	}

	emotion := model.Emotion(req.Emotion)

	var tagIDs []uuid.UUID
	for _, idStr := range req.TagIDs {
		id, err := uuid.Parse(idStr)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "잘못된 태그 ID입니다.")
			return
		}
		tagIDs = append(tagIDs, id)
	}

	record, err := h.recordService.Create(
		c.Request.Context(), userID, emotion,
		req.Text, req.PhotoURL, req.PhotoThumbnailURL,
		req.RecordedAt, tagIDs,
	)
	if err != nil {
		status, errResp := mapError(err)
		response.Error(c, status, errResp.Code, errResp.Message)
		return
	}

	response.Success(c, http.StatusCreated, toRecordResponse(record))
}

func (h *RecordHandler) List(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	var req dto.ListRecordsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "잘못된 요청입니다.")
		return
	}

	records, err := h.recordService.List(c.Request.Context(), userID, req.Cursor, req.Limit)
	if err != nil {
		status, errResp := mapError(err)
		response.Error(c, status, errResp.Code, errResp.Message)
		return
	}

	var items []dto.RecordResponse
	for _, r := range records {
		items = append(items, toRecordResponse(r))
	}

	var nextCursor *string
	if len(records) == req.Limit && len(records) > 0 {
		last := records[len(records)-1].ID.String()
		nextCursor = &last
	}

	response.Success(c, http.StatusOK, gin.H{
		"records":     items,
		"next_cursor": nextCursor,
	})
}

func (h *RecordHandler) Update(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	recordID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "잘못된 기록 ID입니다.")
		return
	}

	var req dto.UpdateRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "잘못된 요청입니다.")
		return
	}

	var emotion *model.Emotion
	if req.Emotion != nil {
		e := model.Emotion(*req.Emotion)
		emotion = &e
	}

	var tagIDs *[]uuid.UUID
	if req.TagIDs != nil {
		ids := make([]uuid.UUID, len(*req.TagIDs))
		for i, idStr := range *req.TagIDs {
			id, err := uuid.Parse(idStr)
			if err != nil {
				response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "잘못된 태그 ID입니다.")
				return
			}
			ids[i] = id
		}
		tagIDs = &ids
	}

	record, err := h.recordService.Update(
		c.Request.Context(), userID, recordID,
		emotion, req.Text, req.PhotoURL, req.PhotoThumbnailURL,
		req.RecordedAt, tagIDs,
	)
	if err != nil {
		status, errResp := mapError(err)
		response.Error(c, status, errResp.Code, errResp.Message)
		return
	}

	response.Success(c, http.StatusOK, toRecordResponse(record))
}

func (h *RecordHandler) Delete(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	recordID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "잘못된 기록 ID입니다.")
		return
	}

	if err := h.recordService.Delete(c.Request.Context(), userID, recordID); err != nil {
		status, errResp := mapError(err)
		response.Error(c, status, errResp.Code, errResp.Message)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"message": "기록이 삭제되었습니다."})
}

func (h *RecordHandler) Calendar(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	var req dto.CalendarRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "year와 month를 입력해주세요.")
		return
	}

	days, err := h.recordService.Calendar(c.Request.Context(), userID, req.Year, req.Month)
	if err != nil {
		status, errResp := mapError(err)
		response.Error(c, status, errResp.Code, errResp.Message)
		return
	}

	response.Success(c, http.StatusOK, days)
}

func (h *RecordHandler) Report(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	var req dto.ReportRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_INPUT", "year와 month를 입력해주세요.")
		return
	}

	report, err := h.recordService.Report(c.Request.Context(), userID, req.Year, req.Month)
	if err != nil {
		status, errResp := mapError(err)
		response.Error(c, status, errResp.Code, errResp.Message)
		return
	}

	response.Success(c, http.StatusOK, report)
}

func toRecordResponse(r *model.EmotionRecord) dto.RecordResponse {
	var tags []dto.TagBrief
	for _, t := range r.Tags {
		tags = append(tags, dto.TagBrief{
			ID:   t.ID.String(),
			Name: t.Name,
		})
	}
	if tags == nil {
		tags = []dto.TagBrief{}
	}

	return dto.RecordResponse{
		ID:                r.ID.String(),
		Emotion:           string(r.Emotion),
		Text:              r.Text,
		PhotoURL:          r.PhotoURL,
		PhotoThumbnailURL: r.PhotoThumbnailURL,
		Visibility:        r.Visibility,
		RecordedAt:        r.RecordedAt,
		CreatedAt:         r.CreatedAt,
		Tags:              tags,
	}
}
