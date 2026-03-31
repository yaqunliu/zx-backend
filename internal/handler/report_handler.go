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

type ReportHandler struct {
	reportService service.ReportService
}

func NewReportHandler(reportService service.ReportService) *ReportHandler {
	return &ReportHandler{
		reportService: reportService,
	}
}

// CreateCoreSummaryReport 创建核心摘要报告
// @Summary      创建核心摘要报告
// @Description  根据股票代码创建核心摘要报告，后台异步生成
// @Tags         报告
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body types.CreateCoreSummaryReportRequest true "创建核心摘要报告请求"
// @Success      200 {object} types.Response{data=types.CreateCoreSummaryReportResponse} "成功"
// @Failure      500 {object} types.Response "失败"
// @Router       /v1/report/core-summary [post]
func (h *ReportHandler) CreateCoreSummaryReport(c *gin.Context) {
	var req types.CreateCoreSummaryReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInvalidParams, appErrors.ErrInvalidParams.Message))
		return
	}

	// 从 context 中获取用户 UUID
	userUUID := middleware.GetUserUUID(c)
	if userUUID == "" {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeUnauthorized, appErrors.ErrUnauthorized.Message))
		return
	}

	resp, err := h.reportService.CreateCoreSummaryReport(c, userUUID, req.StockCode)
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

// GetCoreSummaryReport 获取核心摘要报告详情
// @Summary      获取核心摘要报告详情
// @Description  根据报告UUID获取核心摘要报告的详细信息，包括生成状态、进度和内容
// @Tags         报告
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "报告UUID"
// @Success      200 {object} types.Response{data=types.GetCoreSummaryReportResponse} "成功"
// @Failure      500 {object} types.Response "失败"
// @Router       /v1/report/core-summary/{id} [get]
func (h *ReportHandler) GetCoreSummaryReport(c *gin.Context) {
	// 从路径参数获取报告UUID
	var uriParams struct {
		ID string `uri:"id" binding:"required"`
	}
	if err := c.ShouldBindUri(&uriParams); err != nil {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInvalidParams, appErrors.ErrInvalidParams.Message))
		return
	}

	// 从 context 中获取用户 UUID
	userUUID := middleware.GetUserUUID(c)
	if userUUID == "" {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeUnauthorized, appErrors.ErrUnauthorized.Message))
		return
	}

	resp, err := h.reportService.GetCoreSummaryReport(c, userUUID, uriParams.ID)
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

// CreateDeepResearchReport 创建深度研究报告
// @Summary      创建深度研究报告
// @Description  根据股票代码创建深度研究报告，后台异步生成
// @Tags         报告
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body types.CreateDeepResearchReportRequest true "创建深度研究报告请求"
// @Success      200 {object} types.Response{data=types.CreateDeepResearchReportResponse} "成功"
// @Failure      500 {object} types.Response "失败"
// @Router       /v1/report/deep-research [post]
func (h *ReportHandler) CreateDeepResearchReport(c *gin.Context) {
	var req types.CreateDeepResearchReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInvalidParams, appErrors.ErrInvalidParams.Message))
		return
	}

	// 从 context 中获取用户 UUID
	userUUID := middleware.GetUserUUID(c)
	if userUUID == "" {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeUnauthorized, appErrors.ErrUnauthorized.Message))
		return
	}

	resp, err := h.reportService.CreateDeepResearchReport(c, userUUID, req.StockCode)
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

// GetDeepResearchReport 获取深度研究报告详情
// @Summary      获取深度研究报告详情
// @Description  根据报告UUID获取深度研究报告的详细信息，包括生成状态、进度和内容
// @Tags         报告
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "报告UUID"
// @Success      200 {object} types.Response{data=types.GetDeepResearchReportResponse} "成功"
// @Failure      500 {object} types.Response "失败"
// @Router       /v1/report/deep-research/{id} [get]
func (h *ReportHandler) GetDeepResearchReport(c *gin.Context) {
	// 从路径参数获取报告UUID
	var uriParams struct {
		ID string `uri:"id" binding:"required"`
	}
	if err := c.ShouldBindUri(&uriParams); err != nil {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInvalidParams, appErrors.ErrInvalidParams.Message))
		return
	}

	// 从 context 中获取用户 UUID
	userUUID := middleware.GetUserUUID(c)
	if userUUID == "" {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeUnauthorized, appErrors.ErrUnauthorized.Message))
		return
	}

	resp, err := h.reportService.GetDeepResearchReport(c, userUUID, uriParams.ID)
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
