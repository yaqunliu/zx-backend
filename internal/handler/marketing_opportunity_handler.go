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

type MarketingOpportunityHandler struct {
	service service.MarketingOpportunityService
}

func NewMarketingOpportunityHandler(service service.MarketingOpportunityService) *MarketingOpportunityHandler {
	return &MarketingOpportunityHandler{
		service: service,
	}
}

// CreateAnalysis 创建营销机会分析
// @Summary      创建营销机会分析
// @Description  根据股票代码创建营销机会分析，后台异步生成
// @Tags         营销机会
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body types.CreateMarketingOpportunityRequest true "创建营销机会分析请求"
// @Success      200 {object} types.Response{data=types.CreateMarketingOpportunityResponse} "成功"
// @Failure      500 {object} types.Response "失败"
// @Router       /v1/marketing-opportunity [post]
func (h *MarketingOpportunityHandler) CreateAnalysis(c *gin.Context) {
	var req types.CreateMarketingOpportunityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInvalidParams, appErrors.ErrInvalidParams.Message))
		return
	}

	userUUID := middleware.GetUserUUID(c)
	if userUUID == "" {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeUnauthorized, appErrors.ErrUnauthorized.Message))
		return
	}

	resp, err := h.service.CreateAnalysis(c, userUUID, req.StockCode)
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

// GetAnalysis 获取营销机会分析结果
// @Summary      获取营销机会分析结果
// @Description  根据分析ID获取营销机会分析的详细信息，包括生成状态、进度和内容
// @Tags         营销机会
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "分析ID"
// @Success      200 {object} types.Response{data=types.GetMarketingOpportunityResponse} "成功"
// @Failure      500 {object} types.Response "失败"
// @Router       /v1/marketing-opportunity/{id} [get]
func (h *MarketingOpportunityHandler) GetAnalysis(c *gin.Context) {
	analysisID := c.Param("id")

	userUUID := middleware.GetUserUUID(c)
	if userUUID == "" {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeUnauthorized, appErrors.ErrUnauthorized.Message))
		return
	}

	resp, err := h.service.GetAnalysis(c, userUUID, analysisID)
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
