package core_summary

import (
	"context"
	"zx-backend/internal/llm"
	"zx-backend/internal/task"
	"zx-backend/internal/task/handler"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// 定义3个阶段的配置
var (
	Stage1Config = &handler.StageConfig[*task.CoreSummaryPayload]{
		StageOrder:  1,
		StageName:   "Stage1",
		Executor:    &Stage1Executor{},
		NextStage:   task.StageGenerateIndustryInfo,
		IsLastStage: false,
		EnqueueFunc: func(ctx context.Context, payload *task.CoreSummaryPayload, stage task.Stage) error {
			taskClient := task.NewTaskClient(nil)
			return taskClient.EnqueueCoreSummaryStage(ctx, *payload, stage)
		},
	}

	Stage2Config = &handler.StageConfig[*task.CoreSummaryPayload]{
		StageOrder:  2,
		StageName:   "Stage2",
		Executor:    &Stage2Executor{},
		NextStage:   task.StageGenerateInvestmentLogic,
		IsLastStage: false,
		EnqueueFunc: func(ctx context.Context, payload *task.CoreSummaryPayload, stage task.Stage) error {
			taskClient := task.NewTaskClient(nil)
			return taskClient.EnqueueCoreSummaryStage(ctx, *payload, stage)
		},
	}

	Stage3Config = &handler.StageConfig[*task.CoreSummaryPayload]{
		StageOrder:  3,
		StageName:   "Stage3",
		Executor:    &Stage3Executor{},
		NextStage:   0, // 最后一个阶段，没有下一个阶段
		IsLastStage: true,
		EnqueueFunc: func(ctx context.Context, payload *task.CoreSummaryPayload, stage task.Stage) error {
			taskClient := task.NewTaskClient(nil)
			return taskClient.EnqueueCoreSummaryStage(ctx, *payload, stage)
		},
	}
)

// NewStage1Handler 创建阶段1处理器
func NewStage1Handler(db *gorm.DB, redis *redis.Client, llmClient llm.Client) *handler.GenericStageHandler[*task.CoreSummaryPayload] {
	Stage1Config.EnqueueFunc = func(ctx context.Context, payload *task.CoreSummaryPayload, stage task.Stage) error {
		taskClient := task.NewTaskClient(redis)
		return taskClient.EnqueueCoreSummaryStage(ctx, *payload, stage)
	}
	return handler.NewGenericStageHandler(db, redis, llmClient, Stage1Config)
}

// NewStage2Handler 创建阶段2处理器
func NewStage2Handler(db *gorm.DB, redis *redis.Client, llmClient llm.Client) *handler.GenericStageHandler[*task.CoreSummaryPayload] {
	Stage2Config.EnqueueFunc = func(ctx context.Context, payload *task.CoreSummaryPayload, stage task.Stage) error {
		taskClient := task.NewTaskClient(redis)
		return taskClient.EnqueueCoreSummaryStage(ctx, *payload, stage)
	}
	return handler.NewGenericStageHandler(db, redis, llmClient, Stage2Config)
}

// NewStage3Handler 创建阶段3处理器
func NewStage3Handler(db *gorm.DB, redis *redis.Client, llmClient llm.Client) *handler.GenericStageHandler[*task.CoreSummaryPayload] {
	Stage3Config.EnqueueFunc = func(ctx context.Context, payload *task.CoreSummaryPayload, stage task.Stage) error {
		taskClient := task.NewTaskClient(redis)
		return taskClient.EnqueueCoreSummaryStage(ctx, *payload, stage)
	}
	return handler.NewGenericStageHandler(db, redis, llmClient, Stage3Config)
}
