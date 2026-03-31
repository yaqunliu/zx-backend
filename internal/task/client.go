package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
)

type TaskClient struct {
	client *asynq.Client
}

func NewTaskClient(redis *redis.Client) *TaskClient {
	return &TaskClient{
		client: asynq.NewClient(asynq.RedisClientOpt{
			Addr:     redis.Options().Addr,
			Password: redis.Options().Password,
			DB:       redis.Options().DB,
		}),
	}
}

// Close 关闭客户端
func (c *TaskClient) Close() error {
	return c.client.Close()
}

const MaxRetryCount = 3

// EnqueueCoreSummaryStage 将核心摘要任务加入队列
func (c *TaskClient) EnqueueCoreSummaryStage(ctx context.Context, payload CoreSummaryPayload, stage Stage) error {
	// 根据 stage 获取对应的任务类型
	var taskType string
	switch stage {
	case StageGenerateCompanyInfo:
		taskType = TypeCoreSummaryStage1
	case StageGenerateIndustryInfo:
		taskType = TypeCoreSummaryStage2
	case StageGenerateInvestmentLogic:
		taskType = TypeCoreSummaryStage3
	default:
		return fmt.Errorf("invalid stage: %s", stage)
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload failed: %w", err)
	}

	task := asynq.NewTask(taskType, data)
	taskID := fmt.Sprintf("%s:stage%d", payload.ReportUUID, stage.Int())

	_, err = c.client.EnqueueContext(ctx, task,
		asynq.MaxRetry(MaxRetryCount), // 最多重试3次
		asynq.Timeout(5*time.Minute),  // 超时5分钟
		asynq.Queue("core_summary"),   // 使用专门的队列
		asynq.TaskID(taskID),          // 唯一ID
	)
	return err
}

// EnqueueDeepResearchStage 将深度研究报告任务加入队列
func (c *TaskClient) EnqueueDeepResearchStage(ctx context.Context, payload DeepResearchPayload, stage Stage) error {
	// 根据 stage 获取对应的任务类型
	var taskType string
	switch stage {
	case StageDeepBasicInfo:
		taskType = TypeDeepResearchStage1
	case StageDeepIndustryAnalysis:
		taskType = TypeDeepResearchStage2
	case StageDeepCompanyAnalysis:
		taskType = TypeDeepResearchStage3
	case StageDeepInvestmentAdvice:
		taskType = TypeDeepResearchStage4
	case StageDeepSummary:
		taskType = TypeDeepResearchStage5
	default:
		return fmt.Errorf("invalid deep research stage: %s", stage)
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload failed: %w", err)
	}

	task := asynq.NewTask(taskType, data)
	taskID := fmt.Sprintf("%s:stage%d", payload.ReportUUID, stage.Int())

	_, err = c.client.EnqueueContext(ctx, task,
		asynq.MaxRetry(MaxRetryCount), // 最多重试3次
		asynq.Timeout(5*time.Minute),  // 超时5分钟
		asynq.Queue("deep_research"),  // 使用专门的队列
		asynq.TaskID(taskID),          // 唯一ID
	)
	return err
}

// EnqueueQAGenerate 将 QA 消息生成任务加入队列
func (c *TaskClient) EnqueueQAGenerate(ctx context.Context, payload QAPayload) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload failed: %w", err)
	}

	task := asynq.NewTask(TypeQAGenerate, data)
	taskID := fmt.Sprintf("qa:%s:%d", payload.ConversationID, payload.MessageID)

	_, err = c.client.EnqueueContext(ctx, task,
		asynq.MaxRetry(MaxRetryCount), // 最多重试2次
		asynq.Timeout(3*time.Minute),  // 超时3分钟
		asynq.Queue("qa"),             // 使用专门的队列
		asynq.TaskID(taskID),          // 唯一ID
	)
	return err
}

// EnqueueMarketingOpportunityStage 将营销机会分析任务加入队列（支持3个阶段）
func (c *TaskClient) EnqueueMarketingOpportunityStage(ctx context.Context, payload MarketingOpportunityPayload, stage int) error {
	// 根据 stage 获取对应的任务类型
	var taskType string
	switch stage {
	case 1: // StageMarketingIdentifyPainPoints
		taskType = TypeMarketingOpportunityStage1
	case 2: // StageMarketingMatchPainPoints
		taskType = TypeMarketingOpportunityStage2
	case 3: // StageMarketingGenerateReport
		taskType = TypeMarketingOpportunityStage3
	default:
		return fmt.Errorf("invalid marketing opportunity stage: %d", stage)
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload failed: %w", err)
	}

	task := asynq.NewTask(taskType, data)
	taskID := fmt.Sprintf("marketing_opportunity:%s:stage%d", payload.AnalysisID, stage)

	_, err = c.client.EnqueueContext(ctx, task,
		asynq.MaxRetry(MaxRetryCount),        // 最多重试3次
		asynq.Timeout(10*time.Minute),        // 超时10分钟（营销分析可能需要更长时间）
		asynq.Queue("marketing_opportunity"), // 使用专门的队列
		asynq.TaskID(taskID),                 // 唯一ID
	)
	return err
}

// EnqueueReportUpload 将报告上传 COS 任务加入队列
func (c *TaskClient) EnqueueReportUpload(ctx context.Context, payload ReportUploadPayload) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload failed: %w", err)
	}

	t := asynq.NewTask(TypeReportUpload, data)
	_, err = c.client.EnqueueContext(ctx, t,
		asynq.MaxRetry(2),              // 最多重试2次
		asynq.Timeout(5*time.Minute),   // 超时5分钟
		asynq.Queue("report_upload"),    // 使用专门队列
		asynq.TaskID(payload.TaskID),   // 与 Redis key 一致
	)
	return err
}
