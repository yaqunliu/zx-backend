package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"zx-backend/internal/logger"
	"zx-backend/internal/model"
	"zx-backend/internal/repository"
	"zx-backend/internal/task"
	"zx-backend/internal/types"
	"zx-backend/pkg/errors"
)

type QAService interface {
	SendMessage(ctx context.Context, userUUID string, req *types.SendMessageRequest) (*types.SendMessageResponse, error)
	GetConversation(ctx context.Context, userUUID string, conversationID string) (*types.GetConversationResponse, error)
	GetMessages(ctx context.Context, userUUID string, conversationID string) (*types.GetMessagesResponse, error)
}

type qaService struct {
	historyRecordRepo  repository.HistoryRecordRepository
	qaConversationRepo repository.QAConversationRepository
	qaMessageRepo      repository.QAMessageRepository
	taskClient         *task.TaskClient
}

func NewQAService(
	historyRecordRepo repository.HistoryRecordRepository,
	redisClient *redis.Client,
	qaConversationRepo repository.QAConversationRepository,
	qaMessageRepo repository.QAMessageRepository,
) QAService {
	return &qaService{
		historyRecordRepo:  historyRecordRepo,
		qaConversationRepo: qaConversationRepo,
		qaMessageRepo:      qaMessageRepo,
		taskClient:         task.NewTaskClient(redisClient),
	}
}

// SendMessage 发送消息（同步部分：立即返回）
func (s *qaService) SendMessage(ctx context.Context, userUUID string, req *types.SendMessageRequest) (*types.SendMessageResponse, error) {
	var conversation *model.QAConversation
	var isNewConv bool

	// 1. 判断是新建还是继续对话
	if req.ConversationID == "" {
		// ========== 新建对话 ==========
		conversationID := uuid.New().String()
		conversation = &model.QAConversation{
			ConversationID:  conversationID,
			UserUUID:        userUUID,
			ContextReportID: req.ReportID,
			Status:          model.ConversationStatusActive,
			Title:           "新对话",
		}
		if err := s.qaConversationRepo.Create(conversation); err != nil {
			logger.Error("Failed to create QA conversation",
				zap.Error(err),
				zap.String("conversation_id", conversationID),
				zap.String("user_uuid", userUUID),
			)
			return nil, errors.ErrQAConversationCreateFailed
		}
		isNewConv = true

		// 创建历史记录（暂时无标题，待 Worker 更新）
		historyRecord := &model.HistoryRecord{
			UserUUID:   userUUID,
			RelationID: conversationID,
			Type:       model.ReportTypeQA,
			Title:      "新对话",
			Status:     model.HistoryRecordStateActive,
		}
		if err := s.historyRecordRepo.Create(historyRecord); err != nil {
			logger.Error("Failed to create history record for QA conversation",
				zap.Error(err),
				zap.String("conversation_id", conversationID),
				zap.String("user_uuid", userUUID),
			)
			return nil, errors.ErrHistoryRecordCreateFailed
		}
	} else {
		// ========== 继续对话 ==========
		var err error
		conversation, err = s.qaConversationRepo.GetByID(req.ConversationID)
		if err != nil {
			logger.Error("Failed to get QA conversation",
				zap.Error(err),
				zap.String("conversation_id", req.ConversationID),
				zap.String("user_uuid", userUUID),
			)
			return nil, errors.ErrQAConversationNotFound
		}
		if conversation.UserUUID != userUUID {
			return nil, errors.ErrQAUnauthorized
		}
		isNewConv = false
	}

	// 2. 保存用户问题到数据库（assistant_answer 为空）
	qaMessage := &model.QAMessage{
		ConversationID:     conversation.ConversationID,
		UserQuestion:       req.Question,
		IsFinancialRelated: false, // 待 Worker 判断
		AssistantAnswer:    "",    // 待 Worker 生成
		IsComplete:         false, // 标记为未完成
	}
	if err := s.qaMessageRepo.Create(qaMessage); err != nil {
		logger.Error("Failed to create QA message",
			zap.Error(err),
			zap.String("conversation_id", conversation.ConversationID),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrQAMessageCreateFailed
	}

	// 3. 先入队任务，确保任务会被处理
	payload := task.QAPayload{
		ConversationID: conversation.ConversationID,
		MessageID:      qaMessage.ID,
	}
	if err := s.taskClient.EnqueueQAGenerate(ctx, payload); err != nil {
		logger.Error("Failed to enqueue QA task",
			zap.Error(err),
			zap.String("conversation_id", conversation.ConversationID),
			zap.Uint("message_id", qaMessage.ID),
		)
		return nil, errors.ErrQATaskEnqueueFailed
	}

	// 4. 返回响应
	resp := &types.SendMessageResponse{
		ConversationID:    conversation.ConversationID,
		IsNewConversation: isNewConv,
		MessageID:         qaMessage.ID,
		UserQuestion:      qaMessage.UserQuestion,
		AssistantAnswer:   "", // 空回答，前端会轮询获取
		CreatedAt:         qaMessage.CreatedAt,
	}

	return resp, nil
}

// GetConversation 获取对话详情
func (s *qaService) GetConversation(ctx context.Context, userUUID string, conversationID string) (*types.GetConversationResponse, error) {
	conversation, err := s.qaConversationRepo.GetByID(conversationID)
	if err != nil {
		logger.Error("Failed to get QA conversation",
			zap.Error(err),
			zap.String("conversation_id", conversationID),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrQAConversationNotFound
	}

	if conversation.UserUUID != userUUID {
		return nil, errors.ErrQAUnauthorized
	}

	// 动态统计消息数量
	messageCount, _ := s.qaMessageRepo.CountByConversationID(conversationID)

	lastMessageAt := time.Now()
	if conversation.LastMessageAt != nil {
		lastMessageAt = *conversation.LastMessageAt
	}

	return &types.GetConversationResponse{
		ConversationID:  conversation.ConversationID,
		Title:           conversation.Title,
		HasReportCtx:    conversation.ContextReportID != "",
		ContextReportID: conversation.ContextReportID,
		MessageCount:    messageCount,
		LastMessageAt:   lastMessageAt,
		CreatedAt:       conversation.CreatedAt,
	}, nil
}

// GetMessages 获取消息列表
func (s *qaService) GetMessages(ctx context.Context, userUUID string, conversationID string) (*types.GetMessagesResponse, error) {
	// 验证权限
	conversation, err := s.qaConversationRepo.GetByID(conversationID)
	if err != nil {
		logger.Error("Failed to get QA conversation for messages",
			zap.Error(err),
			zap.String("conversation_id", conversationID),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrQAConversationNotFound
	}

	if conversation.UserUUID != userUUID {
		return nil, errors.ErrQAUnauthorized
	}

	// 获取消息列表
	messages, err := s.qaMessageRepo.GetByConversationID(conversationID)
	if err != nil {
		logger.Error("Failed to query QA messages",
			zap.Error(err),
			zap.String("conversation_id", conversationID),
			zap.String("user_uuid", userUUID),
		)
		return nil, errors.ErrQAMessageQueryFailed
	}

	// 转换为响应格式
	items := make([]types.QAMessageItem, len(messages))
	for i, msg := range messages {
		items[i] = types.QAMessageItem{
			MessageID:          msg.ID,
			UserQuestion:       msg.UserQuestion,
			IsFinancialRelated: msg.IsFinancialRelated,
			AssistantAnswer:    msg.AssistantAnswer,
			IsComplete:         msg.IsComplete,
			CreatedAt:          msg.CreatedAt,
		}
	}

	return &types.GetMessagesResponse{
		Messages: items,
	}, nil
}
