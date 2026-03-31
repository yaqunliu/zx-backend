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

// ReportService 报告服务接口
type ReportService interface {
	// CreateCoreSummaryReport 创建核心摘要报告
	CreateCoreSummaryReport(c *gin.Context, userUUID string, stockCode string) (*types.CreateCoreSummaryReportResponse, error)
	// GetCoreSummaryReport 获取核心摘要报告详情
	GetCoreSummaryReport(c *gin.Context, userUUID string, reportID string) (*types.GetCoreSummaryReportResponse, error)

	// CreateDeepResearchReport 创建深度研究报告
	CreateDeepResearchReport(c *gin.Context, userUUID string, stockCode string) (*types.CreateDeepResearchReportResponse, error)
	// GetDeepResearchReport 获取深度研究报告详情
	GetDeepResearchReport(c *gin.Context, userUUID string, reportID string) (*types.GetDeepResearchReportResponse, error)
}

type reportService struct {
	redis                  *redis.Client
	historyRecordRepo      repository.HistoryRecordRepository
	reportCoreSummaryRepo  repository.ReportCoreSummaryRepository
	reportDeepResearchRepo repository.ReportDeepResearchRepository
	reportStageRepo        repository.GenerationStageRepository
	taskClient             *task.TaskClient
}

// NewReportService 创建报告服务
func NewReportService(
	redis *redis.Client,
	historyRecordRepo repository.HistoryRecordRepository,
	reportCoreSummaryRepo repository.ReportCoreSummaryRepository,
	reportDeepResearchRepo repository.ReportDeepResearchRepository,
	reportStageRepo repository.GenerationStageRepository,
) ReportService {
	return &reportService{
		redis:                  redis,
		historyRecordRepo:      historyRecordRepo,
		reportCoreSummaryRepo:  reportCoreSummaryRepo,
		reportDeepResearchRepo: reportDeepResearchRepo,
		reportStageRepo:        reportStageRepo,
		taskClient:             task.NewTaskClient(redis),
	}
}

// CreateCoreSummaryReport 创建核心摘要报告
func (s *reportService) CreateCoreSummaryReport(c *gin.Context, userUUID string, stockCode string) (*types.CreateCoreSummaryReportResponse, error) {
	ctx := c.Request.Context()

	// 1. 从 Redis 获取股票基本信息
	stockDetailKey := "stock:detail:" + stockCode
	stockData, err := s.redis.Get(ctx, stockDetailKey).Result()
	if err == redis.Nil {
		return nil, errors.ErrStockNotFound
	}
	if err != nil {
		logger.ErrorCtx(c, "Failed to query stock from Redis for core summary",
			zap.Error(err),
			zap.String("stock_code", stockCode),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrStockQueryFailed
	}

	var stock model.Stock
	if err := json.Unmarshal([]byte(stockData), &stock); err != nil {
		logger.ErrorCtx(c, "Failed to parse stock data for core summary",
			zap.Error(err),
			zap.String("stock_code", stockCode),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrStockParseFailed
	}

	// 2. 生成报告 UUID
	reportUUID := uuid.New().String()

	// 3. 创建历史记录
	historyRecord := &model.HistoryRecord{
		UserUUID:     userUUID,
		RelationID:   reportUUID,
		Type:         model.ReportTypeCoreSummary,
		Title:        fmt.Sprintf("%s(%s) 核心摘要", stock.Name, stockCode),
		Status:       model.ReportStatusPending,
		CurrentStage: 0,
		TotalStages:  3, // 3个生成阶段
	}

	if err := s.historyRecordRepo.Create(historyRecord); err != nil {
		logger.ErrorCtx(c, "Failed to create history record for core summary",
			zap.Error(err),
			zap.String("report_uuid", reportUUID),
			zap.String("user_uuid", userUUID),
			zap.String("stock_code", stockCode),
		)
		return nil, errors.ErrHistoryRecordCreateFailed
	}

	// 4. 创建报告详情记录
	reportDetail := &model.ReportCoreSummary{
		ReportID:  reportUUID,
		StockCode: stockCode,
	}
	if err := s.reportCoreSummaryRepo.Create(reportDetail); err != nil {
		logger.ErrorCtx(c, "Failed to create core summary report detail",
			zap.Error(err),
			zap.String("report_uuid", reportUUID),
			zap.String("user_uuid", userUUID),
			zap.String("stock_code", stockCode),
		)
		return nil, errors.ErrReportCreateFailed
	}

	// 5. 初始化3个生成阶段
	stages := []model.GenerationStage{
		{
			RecordID:   reportUUID,
			StageOrder: 1,
			Status:     model.StageStatusPending,
		},
		{
			RecordID:   reportUUID,
			StageOrder: 2,
			Status:     model.StageStatusPending,
		},
		{
			RecordID:   reportUUID,
			StageOrder: 3,
			Status:     model.StageStatusPending,
		},
	}

	if err := s.reportStageRepo.CreateBatch(stages); err != nil {
		logger.ErrorCtx(c, "Failed to create core summary stages",
			zap.Error(err),
			zap.String("report_uuid", reportUUID),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrReportStageCreateFailed
	}

	// 6. 将第一阶段任务加入队列
	payload := task.CoreSummaryPayload{
		ReportUUID: reportUUID,
		StockCode:  stockCode,
		StockName:  stock.Name,
		Stage:      task.StageGenerateCompanyInfo,
	}

	if err := s.taskClient.EnqueueCoreSummaryStage(ctx, payload, payload.Stage); err != nil {
		// 如果入队失败，更新报告状态为失败
		s.historyRecordRepo.MarkFailed(reportUUID)

		logger.Error("Failed to enqueue core summary stage1 task",
			zap.String("report_uuid", reportUUID),
			zap.Error(err))

		return nil, errors.ErrReportTaskEnqueueFailed
	}

	logger.Info("Core summary report created successfully",
		zap.Uint("history_record_id", historyRecord.ID),
		zap.String("report_uuid", reportUUID),
		zap.String("user_uuid", userUUID),
		zap.String("stock_code", stockCode))

	return &types.CreateCoreSummaryReportResponse{
		ReportID: reportUUID,
		Status:   string(model.ReportStatusPending),
		Message:  "报告创建成功，正在后台生成中",
	}, nil
}

// GetCoreSummaryReport 获取核心摘要报告详情
func (s *reportService) GetCoreSummaryReport(c *gin.Context, userUUID string, reportID string) (*types.GetCoreSummaryReportResponse, error) {
	ctx := c.Request.Context()

	// 1. 查询历史记录
	historyRecord, err := s.historyRecordRepo.FindByRelationID(reportID, userUUID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrReportNotFound
		}
		logger.ErrorCtx(c, "Failed to query history record for core summary",
			zap.Error(err),
			zap.String("report_id", reportID),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrReportQueryFailed
	}

	// 2. 获取报告详情
	reportDetail, err := s.reportCoreSummaryRepo.FindByReportID(reportID)
	if err != nil {
		logger.ErrorCtx(c, "Failed to query core summary report detail",
			zap.Error(err),
			zap.String("report_id", reportID),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrReportDetailQueryFailed
	}

	// 从 Redis 获取股票名称
	stockDetailKey := "stock:detail:" + reportDetail.StockCode
	stockData, err := s.redis.Get(ctx, stockDetailKey).Result()
	var stockName string
	if err == nil {
		var stock model.Stock
		if err := json.Unmarshal([]byte(stockData), &stock); err == nil {
			stockName = stock.Name
		}
	}

	// 获取公司名称
	companyInfo, companyErr := utils.FetchCompanyInfoFromEastmoney(context.TODO(), reportDetail.StockCode)
	if companyErr != nil {
		logger.ErrorCtx(c, "Failed to query company info from eastmoney",
			zap.Error(companyErr),
			zap.String("report_id", reportID),
			zap.String("user_uuid", userUUID),
		)
	}

	// 3. 构建响应
	response := &types.GetCoreSummaryReportResponse{
		ReportID:  reportID,
		StockCode: reportDetail.StockCode,
		StockName: stockName,
		Title:     historyRecord.Title,
		Status:    string(historyRecord.Status),
		CreatedAt: historyRecord.CreatedAt,
	}

	if companyInfo != nil && len(companyInfo.Jbzl) > 0 {
		response.CompanyName = companyInfo.Jbzl[0].OrgName
	}

	if historyRecord.CompletedAt != nil {
		response.CompletedAt = historyRecord.CompletedAt
	}

	// 4. 根据状态返回不同的信息
	switch historyRecord.Status {
	case model.ReportStatusPending, model.ReportStatusProcessing:
		// 生成中，返回进度信息
		response.CurrentStage = historyRecord.CurrentStage
		response.TotalStages = historyRecord.TotalStages

	case model.ReportStatusCompleted:
		// 已完成，返回报告数据
		response.Data = &types.CoreSummaryData{
			IndustryData:    reportDetail.IndustryData,
			CompanyData:     reportDetail.CompanyData,
			InvestmentLogic: reportDetail.InvestmentLogic,
			OtherData:       reportDetail.OtherData,
		}

	case model.ReportStatusFailed:
		// 失败，返回阶段详情
		stages, err := s.reportStageRepo.FindByRecordID(historyRecord.RelationID)
		if err == nil {
			response.Stages = make([]types.ReportStageInfo, 0, len(stages))
			for _, stage := range stages {
				stageInfo := types.ReportStageInfo{
					StageName:    stage.GetStageName(),
					StageOrder:   stage.StageOrder,
					Status:       string(stage.Status),
					RetryCount:   stage.RetryCount,
					ErrorMessage: stage.ErrorMessage,
					LastError:    stage.LastError,
					StartedAt:    stage.StartedAt,
					CompletedAt:  stage.CompletedAt,
				}
				response.Stages = append(response.Stages, stageInfo)
			}
		}
	}

	return response, nil
}

// CreateDeepResearchReport 创建深度研究报告
func (s *reportService) CreateDeepResearchReport(c *gin.Context, userUUID string, stockCode string) (*types.CreateDeepResearchReportResponse, error) {
	ctx := c.Request.Context()

	// 1. 从 Redis 获取股票基本信息
	stockDetailKey := "stock:detail:" + stockCode
	stockData, err := s.redis.Get(ctx, stockDetailKey).Result()
	if err == redis.Nil {
		return nil, errors.ErrStockNotFound
	}
	if err != nil {
		logger.ErrorCtx(c, "Failed to query stock from Redis for deep research",
			zap.Error(err),
			zap.String("stock_code", stockCode),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrStockQueryFailed
	}

	var stock model.Stock
	if err := json.Unmarshal([]byte(stockData), &stock); err != nil {
		logger.ErrorCtx(c, "Failed to parse stock data for deep research",
			zap.Error(err),
			zap.String("stock_code", stockCode),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrStockParseFailed
	}

	// 2. 生成报告 UUID
	reportUUID := uuid.New().String()

	// 3. 创建历史记录
	historyRecord := &model.HistoryRecord{
		UserUUID:     userUUID,
		RelationID:   reportUUID,
		Type:         model.ReportTypeDeepResearch,
		Title:        fmt.Sprintf("%s(%s) 深度研究", stock.Name, stockCode),
		Status:       model.ReportStatusPending,
		CurrentStage: 0,
		TotalStages:  5, // 5个生成阶段
	}

	if err := s.historyRecordRepo.Create(historyRecord); err != nil {
		logger.ErrorCtx(c, "Failed to create history record for deep research",
			zap.Error(err),
			zap.String("report_uuid", reportUUID),
			zap.String("user_uuid", userUUID),
			zap.String("stock_code", stockCode),
		)
		return nil, errors.ErrHistoryRecordCreateFailed
	}

	// 4. 创建报告详情记录
	reportDetail := &model.ReportDeepResearch{
		ReportID:  reportUUID,
		StockCode: stockCode,
	}
	if err := s.reportDeepResearchRepo.Create(reportDetail); err != nil {
		logger.ErrorCtx(c, "Failed to create deep research report detail",
			zap.Error(err),
			zap.String("report_uuid", reportUUID),
			zap.String("user_uuid", userUUID),
			zap.String("stock_code", stockCode),
		)
		return nil, errors.ErrReportCreateFailed
	}

	// 5. 初始化5个生成阶段
	stages := []model.GenerationStage{
		{
			RecordID:   reportUUID,
			StageOrder: 1,
			Status:     model.StageStatusPending,
		},
		{
			RecordID:   reportUUID,
			StageOrder: 2,
			Status:     model.StageStatusPending,
		},
		{
			RecordID:   reportUUID,
			StageOrder: 3,
			Status:     model.StageStatusPending,
		},
		{
			RecordID:   reportUUID,
			StageOrder: 4,
			Status:     model.StageStatusPending,
		},
		{
			RecordID:   reportUUID,
			StageOrder: 5,
			Status:     model.StageStatusPending,
		},
	}

	if err := s.reportStageRepo.CreateBatch(stages); err != nil {
		logger.ErrorCtx(c, "Failed to create deep research stages",
			zap.Error(err),
			zap.String("report_uuid", reportUUID),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrReportStageCreateFailed
	}

	// 6. 将第一阶段任务加入队列
	payload := task.DeepResearchPayload{
		ReportUUID: reportUUID,
		StockCode:  stockCode,
		StockName:  stock.Name,
		Stage:      task.StageDeepBasicInfo,
	}

	if err := s.taskClient.EnqueueDeepResearchStage(ctx, payload, payload.Stage); err != nil {
		// 如果入队失败，更新报告状态为失败
		s.historyRecordRepo.MarkFailed(reportUUID)

		logger.Error("Failed to enqueue deep research stage1 task",
			zap.String("report_uuid", reportUUID),
			zap.Error(err))

		return nil, errors.ErrReportTaskEnqueueFailed
	}

	logger.Info("Deep research report created successfully",
		zap.Uint("history_record_id", historyRecord.ID),
		zap.String("report_uuid", reportUUID),
		zap.String("user_uuid", userUUID),
		zap.String("stock_code", stockCode))

	return &types.CreateDeepResearchReportResponse{
		ReportID: reportUUID,
		Status:   string(model.ReportStatusPending),
		Message:  "报告创建成功，正在后台生成中",
	}, nil
}

// GetDeepResearchReport 获取深度研究报告详情
func (s *reportService) GetDeepResearchReport(c *gin.Context, userUUID string, reportID string) (*types.GetDeepResearchReportResponse, error) {
	ctx := c.Request.Context()

	// 1. 查询历史记录
	historyRecord, err := s.historyRecordRepo.FindByRelationID(reportID, userUUID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrReportNotFound
		}
		logger.ErrorCtx(c, "Failed to query history record for deep research",
			zap.Error(err),
			zap.String("report_id", reportID),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrReportQueryFailed
	}

	// 2. 获取报告详情
	reportDetail, err := s.reportDeepResearchRepo.FindByReportID(reportID)
	if err != nil {
		logger.ErrorCtx(c, "Failed to query deep research report detail",
			zap.Error(err),
			zap.String("report_id", reportID),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrReportDetailQueryFailed
	}

	// 从 Redis 获取股票名称
	stockDetailKey := "stock:detail:" + reportDetail.StockCode
	stockData, err := s.redis.Get(ctx, stockDetailKey).Result()
	var stockName string
	if err == nil {
		var stock model.Stock
		if err := json.Unmarshal([]byte(stockData), &stock); err == nil {
			stockName = stock.Name
		}
	}

	// 获取公司名称
	companyInfo, companyErr := utils.FetchCompanyInfoFromEastmoney(context.TODO(), reportDetail.StockCode)
	if companyErr != nil {
		logger.ErrorCtx(c, "Failed to query company info from eastmoney",
			zap.Error(companyErr),
			zap.String("report_id", reportID),
			zap.String("user_uuid", userUUID),
		)
	}

	// 3. 构建响应
	response := &types.GetDeepResearchReportResponse{
		ReportID:  reportID,
		StockCode: reportDetail.StockCode,
		StockName: stockName,
		Title:     historyRecord.Title,
		Status:    string(historyRecord.Status),
		CreatedAt: historyRecord.CreatedAt,
	}

	if companyInfo != nil && len(companyInfo.Jbzl) > 0 {
		response.CompanyName = companyInfo.Jbzl[0].OrgName
	}

	if historyRecord.CompletedAt != nil {
		response.CompletedAt = historyRecord.CompletedAt
	}

	// 4. 根据状态返回不同的信息
	switch historyRecord.Status {
	case model.ReportStatusPending, model.ReportStatusProcessing:
		// 生成中，返回进度信息
		response.CurrentStage = historyRecord.CurrentStage
		response.TotalStages = historyRecord.TotalStages

	case model.ReportStatusCompleted:
		// 已完成，返回报告数据
		response.Data = &types.DeepResearchData{
			IndustryAnalysis: reportDetail.IndustryAnalysis,
			CompanyAnalysis:  reportDetail.CompanyAnalysis,
			InvestmentAdvice: reportDetail.InvestmentAdvice,
			Summary:          reportDetail.Summary,
			OtherData:        &model.OtherData{},
			References:       make([]types.References, 0),
		}
		if reportDetail.BasicInfo != nil {
			response.Data.OtherData.Executives = reportDetail.BasicInfo.Executives
		}
		if reportDetail.Summary != nil {
			response.Data.OtherData.CoreFeatures = reportDetail.Summary.CoreFeatures
		}
		if reportDetail.CompanyAnalysis != nil {
			if reportDetail.CompanyAnalysis.AnnualReportTitle != "" && reportDetail.CompanyAnalysis.AnnualReportPDFUrl != "" {
				response.Data.References = append(response.Data.References, types.References{
					Name:  reportDetail.CompanyAnalysis.AnnualReportTitle,
					Value: reportDetail.CompanyAnalysis.AnnualReportPDFUrl,
				})
			}
		}

	case model.ReportStatusFailed:
		// 失败，返回阶段详情
		stages, err := s.reportStageRepo.FindByRecordID(historyRecord.RelationID)
		if err == nil {
			response.Stages = make([]types.ReportStageInfo, 0, len(stages))
			for _, stage := range stages {
				stageInfo := types.ReportStageInfo{
					StageName:    stage.GetStageName(),
					StageOrder:   stage.StageOrder,
					Status:       string(stage.Status),
					RetryCount:   stage.RetryCount,
					ErrorMessage: stage.ErrorMessage,
					LastError:    stage.LastError,
					StartedAt:    stage.StartedAt,
					CompletedAt:  stage.CompletedAt,
				}
				response.Stages = append(response.Stages, stageInfo)
			}
		}
	}

	return response, nil
}
