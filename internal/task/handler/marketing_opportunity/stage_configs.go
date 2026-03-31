package marketing_opportunity

import (
	"context"
	"zx-backend/internal/llm"
	"zx-backend/internal/model"
	"zx-backend/internal/task"
	"zx-backend/internal/task/handler"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// 定义3个阶段的配置
var (
	Stage1Config = &handler.StageConfig[*task.MarketingOpportunityPayload]{
		StageOrder:  model.StageMarketingIdentifyPainPoints,
		StageName:   "Stage1",
		Executor:    &Stage1Executor{},
		NextStage:   task.Stage(model.StageMarketingMatchPainPoints),
		IsLastStage: false,
		EnqueueFunc: func(ctx context.Context, payload *task.MarketingOpportunityPayload, stage task.Stage) error {
			taskClient := task.NewTaskClient(nil)
			return taskClient.EnqueueMarketingOpportunityStage(ctx, *payload, int(stage))
		},
	}

	Stage2Config = &handler.StageConfig[*task.MarketingOpportunityPayload]{
		StageOrder:  model.StageMarketingMatchPainPoints,
		StageName:   "Stage2",
		Executor:    &Stage2Executor{},
		NextStage:   task.Stage(model.StageMarketingGenerateReport),
		IsLastStage: false,
		EnqueueFunc: func(ctx context.Context, payload *task.MarketingOpportunityPayload, stage task.Stage) error {
			taskClient := task.NewTaskClient(nil)
			return taskClient.EnqueueMarketingOpportunityStage(ctx, *payload, int(stage))
		},
	}

	Stage3Config = &handler.StageConfig[*task.MarketingOpportunityPayload]{
		StageOrder:  model.StageMarketingGenerateReport,
		StageName:   "Stage3",
		Executor:    &Stage3Executor{},
		NextStage:   0, // 最后一个阶段，没有下一个阶段
		IsLastStage: true,
		EnqueueFunc: func(ctx context.Context, payload *task.MarketingOpportunityPayload, stage task.Stage) error {
			taskClient := task.NewTaskClient(nil)
			return taskClient.EnqueueMarketingOpportunityStage(ctx, *payload, int(stage))
		},
	}
)

// NewStage1Handler 创建阶段1处理器
func NewStage1Handler(db *gorm.DB, redis *redis.Client, llmClient llm.Client) *handler.GenericStageHandler[*task.MarketingOpportunityPayload] {
	Stage1Config.EnqueueFunc = func(ctx context.Context, payload *task.MarketingOpportunityPayload, stage task.Stage) error {
		taskClient := task.NewTaskClient(redis)
		return taskClient.EnqueueMarketingOpportunityStage(ctx, *payload, int(stage))
	}
	return handler.NewGenericStageHandler(db, redis, llmClient, Stage1Config)
}

// NewStage2Handler 创建阶段2处理器
func NewStage2Handler(db *gorm.DB, redis *redis.Client, llmClient llm.Client) *handler.GenericStageHandler[*task.MarketingOpportunityPayload] {
	Stage2Config.EnqueueFunc = func(ctx context.Context, payload *task.MarketingOpportunityPayload, stage task.Stage) error {
		taskClient := task.NewTaskClient(redis)
		return taskClient.EnqueueMarketingOpportunityStage(ctx, *payload, int(stage))
	}
	return handler.NewGenericStageHandler(db, redis, llmClient, Stage2Config)
}

// NewStage3Handler 创建阶段3处理器
func NewStage3Handler(db *gorm.DB, redis *redis.Client, llmClient llm.Client) *handler.GenericStageHandler[*task.MarketingOpportunityPayload] {
	Stage3Config.EnqueueFunc = func(ctx context.Context, payload *task.MarketingOpportunityPayload, stage task.Stage) error {
		taskClient := task.NewTaskClient(redis)
		return taskClient.EnqueueMarketingOpportunityStage(ctx, *payload, int(stage))
	}
	return handler.NewGenericStageHandler(db, redis, llmClient, Stage3Config)
}
