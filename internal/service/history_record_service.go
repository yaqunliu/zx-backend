package service

import (
	"zx-backend/internal/logger"
	"zx-backend/internal/model"
	"zx-backend/internal/repository"
	"zx-backend/internal/types"
	"zx-backend/pkg/errors"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// HistoryRecordService 历史记录服务接口
type HistoryRecordService interface {
	// GetHistoryRecords 获取历史记录
	GetHistoryRecords(c *gin.Context, userUUID string, req types.GetHistoryRecordsRequest) (*types.GetHistoryRecordsResponse, error)
}

type historyRecordService struct {
	historyRecordRepo repository.HistoryRecordRepository
}

// NewHistoryRecordService 创建历史记录服务
func NewHistoryRecordService(historyRecordRepo repository.HistoryRecordRepository) HistoryRecordService {
	return &historyRecordService{
		historyRecordRepo: historyRecordRepo,
	}
}

// GetHistoryRecords 获取历史记录
func (s *historyRecordService) GetHistoryRecords(c *gin.Context, userUUID string, req types.GetHistoryRecordsRequest) (*types.GetHistoryRecordsResponse, error) {
	// 设置默认值
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	// 从 repository 查询
	records, total, err := s.historyRecordRepo.FindByUserUUID(userUUID, model.HistoryRecordType(req.Type), req.Title, req.Page, req.PageSize)
	if err != nil {
		logger.ErrorCtx(c, "Failed to query history records",
			zap.Error(err),
			zap.String("user_uuid", userUUID),
			zap.String("type", req.Type),
			zap.String("title", req.Title),
			zap.Int("page", req.Page),
			zap.Int("page_size", req.PageSize),
		)
		return nil, errors.ErrHistoryRecordQueryFailed
	}

	// 转换为响应格式
	list := make([]types.HistoryRecordItem, len(records))
	for i, record := range records {
		list[i] = types.HistoryRecordItem{
			RecordID:    record.RelationID,
			Type:        string(record.Type),
			Title:       record.Title,
			Status:      string(record.Status),
			CreatedAt:   record.CreatedAt,
			CompletedAt: record.CompletedAt,
		}
	}

	return &types.GetHistoryRecordsResponse{
		Total: int(total),
		List:  list,
	}, nil
}
