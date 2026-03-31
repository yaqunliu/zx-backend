package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"zx-backend/internal/llm"
	"zx-backend/internal/logger"
	"zx-backend/internal/model"
	"zx-backend/internal/task"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// ReportPayload 定义报告任务payload需要实现的接口
type ReportPayload interface {
	GetReportUUID() string
	GetStockCode() string
	GetStage() task.Stage
	SetStage(task.Stage)
}

// StageExecutor 定义每个阶段需要实现的执行函数接口
type StageExecutor[P ReportPayload] interface {
	Execute(ctx context.Context, tx *gorm.DB, payload P, llmClient llm.Client) error
}

// StageConfig 定义每个阶段的配置
type StageConfig[P ReportPayload] struct {
	StageOrder  int                                                          // 阶段序号
	StageName   string                                                       // 阶段名称（用于日志）
	Executor    StageExecutor[P]                                             // 具体执行器
	NextStage   task.Stage                                                   // 下一个阶段（0表示没有下一个阶段）
	IsLastStage bool                                                         // 是否是最后一个阶段
	EnqueueFunc func(ctx context.Context, payload P, stage task.Stage) error // 入队函数
}

// GenericStageHandler 通用的阶段处理器
type GenericStageHandler[P ReportPayload] struct {
	db         *gorm.DB
	redis      *redis.Client
	llmClient  llm.Client
	taskClient *task.TaskClient
	config     *StageConfig[P]
	maxRetry   int
}

// NewGenericStageHandler 创建通用阶段处理器
func NewGenericStageHandler[P ReportPayload](
	db *gorm.DB,
	redis *redis.Client,
	llmClient llm.Client,
	config *StageConfig[P],
) *GenericStageHandler[P] {
	return &GenericStageHandler[P]{
		db:         db,
		redis:      redis,
		llmClient:  llmClient,
		taskClient: task.NewTaskClient(redis),
		config:     config,
		maxRetry:   task.MaxRetryCount,
	}
}

// Handle 处理任务的通用逻辑
func (h *GenericStageHandler[P]) Handle(ctx context.Context, t *asynq.Task) error {
	var payload P
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshal payload failed: %w", err)
	}

	// 检查payload是否为nil（防止空JSON导致的nil pointer）
	if any(payload) == nil {
		return fmt.Errorf("payload is nil after unmarshal")
	}

	// 获取当前阶段信息
	var stage model.GenerationStage
	if err := h.db.Where("record_id = ? AND stage_order = ?", payload.GetReportUUID(), h.config.StageOrder).
		First(&stage).Error; err != nil {
		return fmt.Errorf("get stage failed: %w", err)
	}

	// 从Asynq任务中获取重试次数
	retryCount := 0
	if retried, ok := asynq.GetRetryCount(ctx); ok {
		retryCount = retried
	}

	logger.WorkerInfo(fmt.Sprintf("Starting %s execution", h.config.StageName),
		zap.String("report_uuid", payload.GetReportUUID()),
		zap.String("stock_code", payload.GetStockCode()),
		zap.Int("stage_order", h.config.StageOrder),
		zap.Int("retry_count", retryCount))

	// 如果已经完成，直接跳过（幂等性）
	if stage.Status == model.StageStatusCompleted {
		logger.WorkerInfo(fmt.Sprintf("%s already completed, skipping", h.config.StageName),
			zap.String("report_uuid", payload.GetReportUUID()))

		// 如果不是最后一个阶段，将下一个阶段加入队列
		if !h.config.IsLastStage {
			payload.SetStage(h.config.NextStage)
			return h.config.EnqueueFunc(ctx, payload, payload.GetStage())
		}
		return nil
	}

	// 更新状态为processing
	if err := h.updateStageStatus(payload.GetReportUUID(), retryCount, &stage, model.StageStatusProcessing); err != nil {
		return err
	}

	// 更新历史记录的当前阶段
	h.db.Model(&model.HistoryRecord{}).
		Where("relation_id = ?", payload.GetReportUUID()).
		Updates(map[string]interface{}{
			"current_stage": h.config.StageOrder,
			"status":        model.ReportStatusProcessing,
		})

	// 执行任务
	err := h.db.Transaction(func(tx *gorm.DB) error {
		// 调用具体的执行器
		if err := h.config.Executor.Execute(ctx, tx, payload, h.llmClient); err != nil {
			return err
		}

		// 更新阶段状态为completed
		completedAt := time.Now()
		if err := tx.Model(&model.GenerationStage{}).
			Where("record_id = ? AND stage_order = ?", payload.GetReportUUID(), h.config.StageOrder).
			Updates(map[string]interface{}{
				"status":       model.StageStatusCompleted,
				"completed_at": completedAt,
				"last_error":   nil,
			}).Error; err != nil {
			return fmt.Errorf("update stage status failed: %w", err)
		}

		// 如果是最后一个阶段，更新整个报告状态为completed
		if h.config.IsLastStage {
			if err := tx.Model(&model.HistoryRecord{}).
				Where("relation_id = ?", payload.GetReportUUID()).
				Updates(map[string]interface{}{
					"status":       model.ReportStatusCompleted,
					"completed_at": completedAt,
				}).Error; err != nil {
				return fmt.Errorf("update report status failed: %w", err)
			}
		}

		return nil
	})

	if err != nil {
		// 记录错误信息到数据库
		h.db.Model(&model.GenerationStage{}).
			Where("record_id = ? AND stage_order = ?", payload.GetReportUUID(), h.config.StageOrder).
			Updates(map[string]interface{}{
				"status":     model.StageStatusFailed,
				"last_error": err.Error(),
			})

		// 如果达到最大重试次数，标记整个报告为失败
		if retryCount >= h.maxRetry {
			h.db.Model(&model.HistoryRecord{}).
				Where("relation_id = ?", payload.GetReportUUID()).
				Update("status", model.ReportStatusFailed)

			logger.WorkerError(fmt.Sprintf("%s failed after max retries", h.config.StageName),
				zap.String("report_uuid", payload.GetReportUUID()),
				zap.Int("retry_count", retryCount),
				zap.Error(err))
		}

		return fmt.Errorf("%s execution failed: %w", h.config.StageName, err)
	}

	logMsg := fmt.Sprintf("%s completed successfully", h.config.StageName)
	if h.config.IsLastStage {
		logMsg += ", report generation finished"
	}
	logger.WorkerInfo(logMsg, zap.String("report_uuid", payload.GetReportUUID()))

	// 成功后，如果不是最后一个阶段，将下一个阶段加入队列
	if !h.config.IsLastStage {
		payload.SetStage(h.config.NextStage)
		return h.config.EnqueueFunc(ctx, payload, payload.GetStage())
	}

	return nil
}

// updateStageStatus 更新阶段状态
func (h *GenericStageHandler[P]) updateStageStatus(
	reportUUID string,
	retryCount int,
	stage *model.GenerationStage,
	status model.StageStatus,
) error {
	now := time.Now()
	updates := map[string]interface{}{
		"status":      status,
		"started_at":  now,
		"retry_count": retryCount,
	}

	// 如果是重试，记录上次的错误到历史中
	if retryCount > 0 && stage.LastError != "" {
		errorHistory := stage.ErrorMessage
		if errorHistory != "" {
			errorHistory += "\n---\n"
		}
		errorHistory += fmt.Sprintf("[Retry %d at %s] %s",
			retryCount-1, stage.UpdatedAt.Format(time.RFC3339), stage.LastError)
		updates["error_message"] = errorHistory
	}

	return h.db.Model(&model.GenerationStage{}).
		Where("record_id = ? AND stage_order = ?", reportUUID, h.config.StageOrder).
		Updates(updates).Error
}
