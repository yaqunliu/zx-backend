package handler

import (
	"errors"
	"net/http"
	"zx-backend/internal/middleware"
	"zx-backend/internal/service"
	"zx-backend/internal/types"
	appErrors "zx-backend/pkg/errors"

	"github.com/gin-gonic/gin"
)

type HistoryRecordHandler struct {
	historyRecordService service.HistoryRecordService
}

func NewHistoryRecordHandler(historyRecordService service.HistoryRecordService) *HistoryRecordHandler {
	return &HistoryRecordHandler{
		historyRecordService: historyRecordService,
	}
}

// GetHistoryRecords 获取历史记录列表
// @Summary      获取历史记录列表
// @Description  获取用户的历史记录（包括报告等），支持分页、类型筛选和标题模糊搜索
// @Tags         历史记录
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        page query int false "页码" default(1)
// @Param        page_size query int false "每页数量" default(20)
// @Param        type query string false "记录类型（如：core_summary）"
// @Param        title query string false "标题模糊搜索"
// @Success      200 {object} types.Response{data=types.GetHistoryRecordsResponse} "成功"
// @Failure      500 {object} types.Response "失败"
// @Router       /v1/history-records [get]
func (h *HistoryRecordHandler) GetHistoryRecords(c *gin.Context) {
	var req types.GetHistoryRecordsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInvalidParams, appErrors.ErrInvalidParams.Message))
		return
	}

	// 设置默认值
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	// 从 context 中获取用户 UUID
	userUUID := middleware.GetUserUUID(c)
	if userUUID == "" {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeUnauthorized, appErrors.ErrUnauthorized.Message))
		return
	}

	resp, err := h.historyRecordService.GetHistoryRecords(c, userUUID, req)
	if err != nil {
		var appErr *appErrors.AppError
		if errors.As(err, &appErr) {
			c.JSON(http.StatusOK, types.Error(appErr.Code, appErr.Message))
		} else {
			c.JSON(http.StatusOK, types.Error(appErrors.CodeInternalError, err.Error()))
		}
		return
	}

	c.JSON(http.StatusOK, types.Success(resp))
}
