package handler

import (
	"errors"
	"net/http"
	"zx-backend/internal/service"
	"zx-backend/internal/types"
	appErrors "zx-backend/pkg/errors"

	"github.com/gin-gonic/gin"
)

type StockHandler struct {
	stockService service.StockService
}

func NewStockHandler(stockService service.StockService) *StockHandler {
	return &StockHandler{
		stockService: stockService,
	}
}

// SearchStock 搜索股票
// @Summary      搜索股票
// @Description  根据股票代码或名称搜索股票基础信息。输入6位数字或SH/SZ+6位数字按代码精确搜索，否则按名称模糊搜索
// @Tags         股票
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        q query string true "搜索关键词（股票代码或名称）"
// @Success      200 {object} types.Response{data=[]model.Stock} "成功"
// @Failure      500 {object} types.Response "失败"
// @Router       /v1/stock/search [get]
func (h *StockHandler) SearchStock(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInvalidParams, appErrors.ErrInvalidParams.Message))
		return
	}

	stocks, err := h.stockService.SearchStock(c, query)
	if err != nil {
		var appErr *appErrors.AppError
		if errors.As(err, &appErr) {
			c.JSON(http.StatusOK, types.Error(appErr.Code, appErr.Message))
		} else {
			c.JSON(http.StatusOK, types.Error(appErrors.CodeInternalError, err.Error()))
		}
		return
	}

	c.JSON(http.StatusOK, types.Success(stocks))
}
