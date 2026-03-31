// Package report_upload 实现报告上传腾讯云 COS 的 Asynq 任务处理。
package report_upload

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"
	"zx-backend/internal/task"
	"zx-backend/internal/types"
	"zx-backend/pkg/utils"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
)

// ReportUploadHandler 处理报告上传腾讯云 COS 任务
type ReportUploadHandler struct {
	cosAPI utils.APIPkg
	redis  *redis.Client
}

// NewReportUploadHandler 创建报告上传任务处理器
func NewReportUploadHandler(cosAPI utils.APIPkg, redis *redis.Client) *ReportUploadHandler {
	return &ReportUploadHandler{
		cosAPI: cosAPI,
		redis:  redis,
	}
}

// Handle 执行上传：更新 Redis 为 processing -> 上传 COS -> 写回 success/failed -> 删除临时文件
func (h *ReportUploadHandler) Handle(ctx context.Context, t *asynq.Task) error {
	var payload task.ReportUploadPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshal payload: %w", err)
	}

	statusKey := task.ReportDownloadStatusKeyPrefix + payload.TaskID
	ttl := time.Duration(task.ReportDownloadStatusTTL) * time.Second

	// 更新为 processing
	_ = h.writeStatus(ctx, statusKey, types.DownloadReportStatusResponse{
		Status: "processing",
	}, ttl)

	// 无论成败都删除临时文件
	defer os.Remove(payload.TempFilePath)

	downloadURL, err := h.cosAPI.PutFile(payload.TempFilePath, payload.UniqueFileName, payload.MimeType)
	if err != nil {
		_ = h.writeStatus(ctx, statusKey, types.DownloadReportStatusResponse{
			Status:       "failed",
			ErrorMessage: err.Error(),
		}, ttl)
		return fmt.Errorf("put file to COS: %w", err)
	}

	uploadTime := time.Now().Format("2006-01-02 15:04:05")
	_ = h.writeStatus(ctx, statusKey, types.DownloadReportStatusResponse{
		Status:      "success",
		DownloadURL: downloadURL,
		FileName:    payload.OriginalFileName,
		FileSize:    payload.FileSize,
		UploadTime:  uploadTime,
	}, ttl)
	return nil
}

func (h *ReportUploadHandler) writeStatus(ctx context.Context, key string, status types.DownloadReportStatusResponse, ttl time.Duration) error {
	data, err := json.Marshal(status)
	if err != nil {
		return err
	}
	return h.redis.Set(ctx, key, data, ttl).Err()
}
