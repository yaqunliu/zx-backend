package task

import (
	"context"
	"fmt"
	"time"
	"zx-backend/internal/logger"
	"zx-backend/internal/model"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// RecoveryService 任务恢复服务
type RecoveryService struct {
	db         *gorm.DB
	taskClient *TaskClient
	ticker     *time.Ticker
	stopCh     chan struct{}
}

// NewRecoveryService 创建恢复服务
func NewRecoveryService(db *gorm.DB, redis *redis.Client) *RecoveryService {
	return &RecoveryService{
		db:         db,
		taskClient: NewTaskClient(redis),
		stopCh:     make(chan struct{}),
	}
}

// Start 启动恢复服务
func (r *RecoveryService) Start(interval time.Duration) {
	logger.WorkerInfo("Starting task recovery service",
		zap.Duration("check_interval", interval))

	r.ticker = time.NewTicker(interval)

	go func() {
		for {
			select {
			case <-r.ticker.C:
				r.checkAndRecoverStuckTasks()
			case <-r.stopCh:
				logger.WorkerInfo("Task recovery service stopped")
				return
			}
		}
	}()
}

// Stop 停止恢复服务
func (r *RecoveryService) Stop() {
	logger.WorkerInfo("Stopping task recovery service")
	if r.ticker != nil {
		r.ticker.Stop()
	}
	close(r.stopCh)
}

// checkAndRecoverStuckTasks 检查并恢复卡住的任务
func (r *RecoveryService) checkAndRecoverStuckTasks() {
	ctx := context.Background()

	// 查找所有处于processing状态但超过15分钟没有更新的阶段
	var stuckStages []model.GenerationStage
	stuckThreshold := time.Now().Add(-15 * time.Minute)

	err := r.db.Where("status = ? AND updated_at < ?",
		model.StageStatusProcessing, stuckThreshold).
		Find(&stuckStages).Error

	if err != nil {
		logger.WorkerError("Failed to query stuck stages", zap.Error(err))
		return
	}

	if len(stuckStages) == 0 {
		return
	}

	logger.WorkerInfo("Found stuck stages",
		zap.Int("count", len(stuckStages)))

	// 处理每个卡住的阶段
	for _, stage := range stuckStages {
		r.recoverStage(ctx, stage)
	}
}

// recoverStage 恢复单个阶段
func (r *RecoveryService) recoverStage(ctx context.Context, stage model.GenerationStage) {
	logger.WorkerInfo("Recovering stuck stage",
		zap.String("report_id", stage.RecordID),
		zap.Int("stage_order", stage.StageOrder),
		zap.Time("last_updated", stage.UpdatedAt))

	// 获取历史记录以确定报告类型
	var history model.HistoryRecord
	if err := r.db.Where("relation_id = ?", stage.RecordID).First(&history).Error; err != nil {
		logger.WorkerError("Failed to get history for recovery",
			zap.String("report_id", stage.RecordID),
			zap.Error(err))
		return
	}

	// 将阶段状态标记为failed，让asynq重试机制处理
	if err := r.db.Model(&stage).Updates(map[string]interface{}{
		"status":     model.StageStatusFailed,
		"last_error": "Task stuck, recovered by recovery service",
	}).Error; err != nil {
		logger.WorkerError("Failed to mark stage as failed for recovery",
			zap.String("report_id", stage.RecordID),
			zap.Int("stage_order", stage.StageOrder),
			zap.Error(err))
		return
	}

	// 根据报告类型重新入队任务
	var err error
	switch history.Type {
	case model.ReportTypeCoreSummary:
		err = r.recoverCoreSummaryStage(ctx, stage, history)
	case model.ReportTypeDeepResearch:
		err = r.recoverDeepResearchStage(ctx, stage, history)
	case model.ReportTypeMarketingOpportunity:
		err = r.recoverMarketingOpportunityStage(ctx, stage, history)
	default:
		logger.WorkerError("Unknown report type for recovery",
			zap.String("report_id", stage.RecordID),
			zap.String("type", string(history.Type)))
		return
	}

	if err != nil {
		logger.WorkerError("Failed to re-enqueue stuck task",
			zap.String("report_id", stage.RecordID),
			zap.Int("stage_order", stage.StageOrder),
			zap.Error(err))
		return
	}

	logger.WorkerInfo("Successfully recovered stuck stage",
		zap.String("report_id", stage.RecordID),
		zap.Int("stage_order", stage.StageOrder))
}

func (r *RecoveryService) recoverCoreSummaryStage(ctx context.Context, stage model.GenerationStage, history model.HistoryRecord) error {
	var report model.ReportCoreSummary
	if err := r.db.Where("report_id = ?", stage.RecordID).First(&report).Error; err != nil {
		return fmt.Errorf("failed to get core summary report: %w", err)
	}

	stageEnum := Stage(stage.StageOrder)
	payload := CoreSummaryPayload{
		ReportUUID: stage.RecordID,
		StockCode:  report.StockCode,
		StockName:  history.Title,
		Stage:      stageEnum,
	}

	return r.taskClient.EnqueueCoreSummaryStage(ctx, payload, stageEnum)
}

func (r *RecoveryService) recoverDeepResearchStage(ctx context.Context, stage model.GenerationStage, history model.HistoryRecord) error {
	var report model.ReportDeepResearch
	if err := r.db.Where("report_id = ?", stage.RecordID).First(&report).Error; err != nil {
		return fmt.Errorf("failed to get deep research report: %w", err)
	}

	stageEnum := Stage(stage.StageOrder)
	payload := DeepResearchPayload{
		ReportUUID: stage.RecordID,
		StockCode:  report.StockCode,
		StockName:  history.Title,
		Stage:      stageEnum,
	}

	return r.taskClient.EnqueueDeepResearchStage(ctx, payload, stageEnum)
}

func (r *RecoveryService) recoverMarketingOpportunityStage(ctx context.Context, stage model.GenerationStage, history model.HistoryRecord) error {
	var analysis model.MarketingOpportunityAnalysis
	if err := r.db.Where("analysis_id = ?", stage.RecordID).First(&analysis).Error; err != nil {
		return fmt.Errorf("failed to get marketing opportunity analysis: %w", err)
	}

	payload := MarketingOpportunityPayload{
		AnalysisID: stage.RecordID,
		UserUUID:   analysis.UserUUID,
		StockCode:  analysis.StockCode,
		StockName:  analysis.StockName,
		Stage:      stage.StageOrder,
	}

	return r.taskClient.EnqueueMarketingOpportunityStage(ctx, payload, stage.StageOrder)
}

// RecoverFailedReports 恢复失败的报告（手动触发）
func (r *RecoveryService) RecoverFailedReports(ctx context.Context, maxRetry int) error {
	// 查找所有失败的报告
	var failedReports []model.HistoryRecord
	if err := r.db.Where("status = ? AND type IN ?",
		model.ReportStatusFailed,
		[]model.ReportType{model.ReportTypeCoreSummary, model.ReportTypeDeepResearch, model.ReportTypeMarketingOpportunity}).
		Find(&failedReports).Error; err != nil {
		return fmt.Errorf("failed to query failed reports: %w", err)
	}

	logger.WorkerInfo("Found failed reports for recovery",
		zap.Int("count", len(failedReports)))

	for _, history := range failedReports {
		// 检查失败的阶段
		var failedStages []model.GenerationStage
		if err := r.db.Where("record_id = ? AND status = ?",
			history.RelationID, model.StageStatusFailed).
			Order("stage_order").
			Find(&failedStages).Error; err != nil {
			logger.WorkerError("Failed to query failed stages",
				zap.String("report_id", history.RelationID),
				zap.Error(err))
			continue
		}

		if len(failedStages) == 0 {
			continue
		}

		// 取第一个失败的阶段
		firstFailedStage := failedStages[0]

		// 检查是否超过最大重试次数
		if firstFailedStage.RetryCount >= maxRetry {
			logger.WorkerWarn("Report exceeded max retry count, skipping",
				zap.String("report_id", history.RelationID),
				zap.Int("retry_count", firstFailedStage.RetryCount),
				zap.Int("max_retry", maxRetry))
			continue
		}

		// 重置报告状态为processing
		if err := r.db.Model(&history).Update("status", model.ReportStatusProcessing).Error; err != nil {
			logger.WorkerError("Failed to update report status",
				zap.String("report_id", history.RelationID),
				zap.Error(err))
			continue
		}

		// 根据报告类型重新入队失败的阶段
		var err error
		switch history.Type {
		case model.ReportTypeCoreSummary:
			err = r.recoverCoreSummaryStage(ctx, firstFailedStage, history)
		case model.ReportTypeDeepResearch:
			err = r.recoverDeepResearchStage(ctx, firstFailedStage, history)
		case model.ReportTypeMarketingOpportunity:
			err = r.recoverMarketingOpportunityStage(ctx, firstFailedStage, history)
		default:
			logger.WorkerError("Unknown report type for recovery",
				zap.String("report_id", history.RelationID),
				zap.String("type", string(history.Type)))
			continue
		}

		if err != nil {
			logger.WorkerError("Failed to re-enqueue failed report",
				zap.String("report_id", history.RelationID),
				zap.Int("stage_order", firstFailedStage.StageOrder),
				zap.Error(err))
			continue
		}

		logger.WorkerInfo("Successfully re-enqueued failed report",
			zap.String("report_id", history.RelationID),
			zap.Int("stage_order", firstFailedStage.StageOrder))
	}

	return nil
}
