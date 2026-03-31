package deep_research

import (
	"context"
	"zx-backend/internal/llm"
	"zx-backend/internal/task"
	"zx-backend/internal/task/handler"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// 定义5个阶段的配置
var (
	Stage1Config = &handler.StageConfig[*task.DeepResearchPayload]{
		StageOrder:  1,
		StageName:   "Stage1-BasicInfo",
		Executor:    &Stage1Executor{},
		NextStage:   task.StageDeepIndustryAnalysis,
		IsLastStage: false,
		EnqueueFunc: func(ctx context.Context, payload *task.DeepResearchPayload, stage task.Stage) error {
			taskClient := task.NewTaskClient(nil)
			return taskClient.EnqueueDeepResearchStage(ctx, *payload, stage)
		},
	}

	Stage2Config = &handler.StageConfig[*task.DeepResearchPayload]{
		StageOrder:  2,
		StageName:   "Stage2-IndustryAnalysis",
		Executor:    &Stage2Executor{},
		NextStage:   task.StageDeepCompanyAnalysis,
		IsLastStage: false,
		EnqueueFunc: func(ctx context.Context, payload *task.DeepResearchPayload, stage task.Stage) error {
			taskClient := task.NewTaskClient(nil)
			return taskClient.EnqueueDeepResearchStage(ctx, *payload, stage)
		},
	}

	Stage3Config = &handler.StageConfig[*task.DeepResearchPayload]{
		StageOrder:  3,
		StageName:   "Stage3-CompanyAnalysis",
		Executor:    &Stage3Executor{},
		NextStage:   task.StageDeepInvestmentAdvice,
		IsLastStage: false,
		EnqueueFunc: func(ctx context.Context, payload *task.DeepResearchPayload, stage task.Stage) error {
			taskClient := task.NewTaskClient(nil)
			return taskClient.EnqueueDeepResearchStage(ctx, *payload, stage)
		},
	}

	Stage4Config = &handler.StageConfig[*task.DeepResearchPayload]{
		StageOrder:  4,
		StageName:   "Stage4-InvestmentAdvice",
		Executor:    &Stage4Executor{},
		NextStage:   task.StageDeepSummary,
		IsLastStage: false,
		EnqueueFunc: func(ctx context.Context, payload *task.DeepResearchPayload, stage task.Stage) error {
			taskClient := task.NewTaskClient(nil)
			return taskClient.EnqueueDeepResearchStage(ctx, *payload, stage)
		},
	}

	Stage5Config = &handler.StageConfig[*task.DeepResearchPayload]{
		StageOrder:  5,
		StageName:   "Stage5-Summary",
		Executor:    &Stage5Executor{},
		NextStage:   0, // 最后一个阶段，没有下一个阶段
		IsLastStage: true,
		EnqueueFunc: func(ctx context.Context, payload *task.DeepResearchPayload, stage task.Stage) error {
			taskClient := task.NewTaskClient(nil)
			return taskClient.EnqueueDeepResearchStage(ctx, *payload, stage)
		},
	}
)

// NewStage1Handler 创建阶段1处理器
func NewStage1Handler(db *gorm.DB, redis *redis.Client, llmClient llm.Client) *handler.GenericStageHandler[*task.DeepResearchPayload] {
	Stage1Config.EnqueueFunc = func(ctx context.Context, payload *task.DeepResearchPayload, stage task.Stage) error {
		taskClient := task.NewTaskClient(redis)
		return taskClient.EnqueueDeepResearchStage(ctx, *payload, stage)
	}
	return handler.NewGenericStageHandler(db, redis, llmClient, Stage1Config)
}

// NewStage2Handler 创建阶段2处理器
func NewStage2Handler(db *gorm.DB, redis *redis.Client, llmClient llm.Client) *handler.GenericStageHandler[*task.DeepResearchPayload] {
	Stage2Config.EnqueueFunc = func(ctx context.Context, payload *task.DeepResearchPayload, stage task.Stage) error {
		taskClient := task.NewTaskClient(redis)
		return taskClient.EnqueueDeepResearchStage(ctx, *payload, stage)
	}
	return handler.NewGenericStageHandler(db, redis, llmClient, Stage2Config)
}

// NewStage3Handler 创建阶段3处理器
func NewStage3Handler(db *gorm.DB, redis *redis.Client, llmClient llm.Client) *handler.GenericStageHandler[*task.DeepResearchPayload] {
	Stage3Config.EnqueueFunc = func(ctx context.Context, payload *task.DeepResearchPayload, stage task.Stage) error {
		taskClient := task.NewTaskClient(redis)
		return taskClient.EnqueueDeepResearchStage(ctx, *payload, stage)
	}
	return handler.NewGenericStageHandler(db, redis, llmClient, Stage3Config)
}

// NewStage4Handler 创建阶段4处理器
func NewStage4Handler(db *gorm.DB, redis *redis.Client, llmClient llm.Client) *handler.GenericStageHandler[*task.DeepResearchPayload] {
	Stage4Config.EnqueueFunc = func(ctx context.Context, payload *task.DeepResearchPayload, stage task.Stage) error {
		taskClient := task.NewTaskClient(redis)
		return taskClient.EnqueueDeepResearchStage(ctx, *payload, stage)
	}
	return handler.NewGenericStageHandler(db, redis, llmClient, Stage4Config)
}

// NewStage5Handler 创建阶段5处理器
func NewStage5Handler(db *gorm.DB, redis *redis.Client, llmClient llm.Client) *handler.GenericStageHandler[*task.DeepResearchPayload] {
	Stage5Config.EnqueueFunc = func(ctx context.Context, payload *task.DeepResearchPayload, stage task.Stage) error {
		taskClient := task.NewTaskClient(redis)
		return taskClient.EnqueueDeepResearchStage(ctx, *payload, stage)
	}
	return handler.NewGenericStageHandler(db, redis, llmClient, Stage5Config)
}
