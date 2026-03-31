package service

import (
	"context"
	"encoding/json"
	"fmt"
	"zx-backend/internal/logger"
	"zx-backend/internal/model"
	"zx-backend/internal/repository"
	"zx-backend/internal/task"
	"zx-backend/internal/types"
	"zx-backend/pkg/errors"
	"zx-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type MarketingOpportunityService interface {
	CreateAnalysis(c *gin.Context, userUUID string, stockCode string) (*types.CreateMarketingOpportunityResponse, error)
	GetAnalysis(c *gin.Context, userUUID string, analysisID string) (*types.GetMarketingOpportunityResponse, error)
}

type marketingOpportunityService struct {
	redis                    *redis.Client
	historyRecordRepo        repository.HistoryRecordRepository
	marketingOpportunityRepo repository.MarketingOpportunityRepository
	reportStageRepo          repository.GenerationStageRepository
	taskClient               *task.TaskClient
}

func NewMarketingOpportunityService(
	redis *redis.Client,
	historyRecordRepo repository.HistoryRecordRepository,
	marketingOpportunityRepo repository.MarketingOpportunityRepository,
	reportStageRepo repository.GenerationStageRepository,
) MarketingOpportunityService {
	return &marketingOpportunityService{
		redis:                    redis,
		historyRecordRepo:        historyRecordRepo,
		marketingOpportunityRepo: marketingOpportunityRepo,
		reportStageRepo:          reportStageRepo,
		taskClient:               task.NewTaskClient(redis),
	}
}

func (s *marketingOpportunityService) CreateAnalysis(c *gin.Context, userUUID string, stockCode string) (*types.CreateMarketingOpportunityResponse, error) {
	ctx := c.Request.Context()

	// 1. 从 Redis 获取股票基本信息
	stockDetailKey := "stock:detail:" + stockCode
	stockData, err := s.redis.Get(ctx, stockDetailKey).Result()
	if err == redis.Nil {
		return nil, errors.ErrStockNotFound
	}
	if err != nil {
		logger.ErrorCtx(c, "Failed to query stock from Redis",
			zap.Error(err),
			zap.String("stock_code", stockCode),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrStockQueryFailed
	}

	var stock model.Stock
	if err := json.Unmarshal([]byte(stockData), &stock); err != nil {
		logger.ErrorCtx(c, "Failed to parse stock data",
			zap.Error(err),
			zap.String("stock_code", stockCode),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrStockParseFailed
	}

	// 2. 生成分析 UUID
	analysisID := uuid.New().String()

	// 3. 创建历史记录
	historyRecord := &model.HistoryRecord{
		UserUUID:     userUUID,
		RelationID:   analysisID,
		Type:         model.ReportTypeMarketingOpportunity,
		Title:        fmt.Sprintf("%s(%s) 营销机会分析", stock.Name, stockCode),
		Status:       model.ReportStatusPending,
		CurrentStage: 0,
		TotalStages:  3, // 3阶段任务
	}

	if err := s.historyRecordRepo.Create(historyRecord); err != nil {
		logger.ErrorCtx(c, "Failed to create history record for marketing analysis",
			zap.Error(err),
			zap.String("analysis_id", analysisID),
			zap.String("user_uuid", userUUID),
			zap.String("stock_code", stockCode),
		)
		return nil, errors.ErrHistoryRecordCreateFailed
	}

	// 4. 创建分析记录
	analysis := &model.MarketingOpportunityAnalysis{
		AnalysisID: analysisID,
		UserUUID:   userUUID,
		StockCode:  stockCode,
		StockName:  stock.Name,
		Status:     model.ReportStatusPending,
	}
	if err := s.marketingOpportunityRepo.Create(analysis); err != nil {
		logger.ErrorCtx(c, "Failed to create marketing opportunity analysis",
			zap.Error(err),
			zap.String("analysis_id", analysisID),
			zap.String("user_uuid", userUUID),
			zap.String("stock_code", stockCode),
		)
		return nil, errors.ErrMarketingAnalysisCreateFailed
	}

	// 5. 创建3个阶段记录
	stages := []model.GenerationStage{
		{RecordID: analysisID, StageOrder: model.StageMarketingIdentifyPainPoints, Status: model.StageStatusPending},
		{RecordID: analysisID, StageOrder: model.StageMarketingMatchPainPoints, Status: model.StageStatusPending},
		{RecordID: analysisID, StageOrder: model.StageMarketingGenerateReport, Status: model.StageStatusPending},
	}
	for _, stage := range stages {
		if err := s.reportStageRepo.Create(&stage); err != nil {
			logger.ErrorCtx(c, "Failed to create marketing stage record",
				zap.Error(err),
				zap.String("analysis_id", analysisID),
				zap.String("user_uuid", userUUID),
				zap.Int("stage_order", stage.StageOrder),
			)
			return nil, errors.ErrMarketingStageCreateFailed
		}
	}

	// 6. 将 Stage 1 任务加入队列
	payload := task.MarketingOpportunityPayload{
		AnalysisID: analysisID,
		UserUUID:   userUUID,
		StockCode:  stockCode,
		StockName:  stock.Name,
		Stage:      model.StageMarketingIdentifyPainPoints,
	}

	if err := s.taskClient.EnqueueMarketingOpportunityStage(ctx, payload, model.StageMarketingIdentifyPainPoints); err != nil {
		// 入队失败，更新状态
		s.historyRecordRepo.MarkFailed(analysisID)

		logger.Error("Failed to enqueue marketing opportunity task",
			zap.String("analysis_id", analysisID),
			zap.Error(err))

		return nil, errors.ErrMarketingTaskEnqueueFailed
	}

	logger.Info("Marketing opportunity analysis created successfully",
		zap.String("analysis_id", analysisID),
		zap.String("user_uuid", userUUID),
		zap.String("stock_code", stockCode))

	return &types.CreateMarketingOpportunityResponse{
		AnalysisID: analysisID,
		Status:     string(model.ReportStatusPending),
		Message:    "分析任务创建成功，正在后台处理中",
	}, nil
}

func (s *marketingOpportunityService) GetAnalysis(c *gin.Context, userUUID string, analysisID string) (*types.GetMarketingOpportunityResponse, error) {
	// 1. 查询历史记录（验证权限）
	historyRecord, err := s.historyRecordRepo.FindByRelationID(analysisID, userUUID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrMarketingAnalysisNotFound
		}
		logger.ErrorCtx(c, "Failed to query history record for marketing analysis",
			zap.Error(err),
			zap.String("analysis_id", analysisID),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrHistoryRecordQueryFailed
	}

	// 2. 查询分析详情
	analysis, err := s.marketingOpportunityRepo.FindByAnalysisID(analysisID)
	if err != nil {
		logger.ErrorCtx(c, "Failed to query marketing opportunity analysis",
			zap.Error(err),
			zap.String("analysis_id", analysisID),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrMarketingAnalysisQueryFailed
	}

	// 获取公司名称
	companyInfo, companyErr := utils.FetchCompanyInfoFromEastmoney(context.TODO(), analysis.StockCode)
	if companyErr != nil {
		logger.ErrorCtx(c, "Failed to query company info from eastmoney",
			zap.Error(companyErr),
			zap.String("analysisID", analysisID),
			zap.String("user_uuid", userUUID),
		)
	}

	// 3. 构建响应
	response := &types.GetMarketingOpportunityResponse{
		AnalysisID: analysisID,
		StockCode:  analysis.StockCode,
		StockName:  analysis.StockName,
		Title:      historyRecord.Title,
		Status:     string(historyRecord.Status),
		CreatedAt:  historyRecord.CreatedAt,
	}

	if companyInfo != nil && len(companyInfo.Jbzl) > 0 {
		response.CompanyName = companyInfo.Jbzl[0].OrgName
	}

	if historyRecord.CompletedAt != nil {
		response.CompletedAt = historyRecord.CompletedAt
	}

	// 4. 根据状态返回不同内容
	switch historyRecord.Status {
	case model.ReportStatusPending, model.ReportStatusProcessing:
		response.CurrentStage = historyRecord.CurrentStage
		response.TotalStages = historyRecord.TotalStages

	case model.ReportStatusCompleted:
		response.Data = &types.MarketingOpportunityData{
			CompanyProfile:              analysis.CompanyProfile,
			CompanyLevelOpportunities:   analysis.CompanyLevelOpportunities,
			ExecutiveLevelOpportunities: analysis.ExecutiveLevelOpportunities,
			Summary:                     analysis.Summary,
		}

	case model.ReportStatusFailed:
		// 查找失败的阶段（从 Stage 1 开始依次查找）
		for _, stageOrder := range []int{
			model.StageMarketingIdentifyPainPoints,
			model.StageMarketingMatchPainPoints,
			model.StageMarketingGenerateReport,
		} {
			stage, err := s.reportStageRepo.FindByRecordIDAndStageOrder(analysisID, stageOrder)
			if err == nil && stage.Status == model.StageStatusFailed {
				// 返回第一个失败阶段的错误信息
				response.ErrorMessage = stage.ErrorMessage
				response.LastError = stage.LastError
				break
			}
		}
	}

	return response, nil
}
