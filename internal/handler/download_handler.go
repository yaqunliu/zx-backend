package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"zx-backend/config"
	"zx-backend/internal/task"
	"zx-backend/internal/types"
	appErrors "zx-backend/pkg/errors"
	"zx-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const reportDownloadStatusTTL = time.Hour

type DownloadHandler struct {
	cosAPI     utils.APIPkg
	redis      *redis.Client
	taskClient *task.TaskClient
}

func NewDownloadHandler(cfg *config.COSConfig, redisClient *redis.Client) *DownloadHandler {
	return &DownloadHandler{
		cosAPI:     utils.NewCOSAPI(nil, cfg),
		redis:      redisClient,
		taskClient: task.NewTaskClient(redisClient),
	}
}

// DownloadReport 上传报告文件，异步处理，立即返回 task_id
// @Summary      上传报告（异步）
// @Description  接收报告内容（form data），落盘后立即返回 task_id，COS 上传由后台任务执行，前端通过 GET /v1/report/download/status/:task_id 轮询状态与下载链接
// @Tags         下载
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        file formData file true "报告文件"
// @Success      200 {object} types.Response{data=types.DownloadReportTaskResponse} "成功，返回 task_id"
// @Failure      400 {object} types.Response "参数错误"
// @Failure      500 {object} types.Response "服务器错误"
// @Router       /v1/report/download [post]
func (h *DownloadHandler) DownloadReport(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeFileUploadMissing, appErrors.ErrFileUploadMissing.Message))
		return
	}

	const maxFileSize = 50 * 1024 * 1024 // 50MB
	if file.Size > maxFileSize {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeFileUploadTooLarge, fmt.Sprintf("文件大小超过限制（最大 %dMB）", maxFileSize/(1024*1024))))
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeFileUploadReadFailed, appErrors.ErrFileUploadReadFailed.Message))
		return
	}
	defer src.Close()

	tempDir := "/app/zx-reports"
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInternalError, "创建临时目录失败"))
		return
	}

	fileExt := filepath.Ext(file.Filename)
	if fileExt == "" {
		fileExt = ".pdf"
	}
	uniqueFileName := fmt.Sprintf("%s_%d%s", strings.TrimSuffix(filepath.Base(file.Filename), fileExt), time.Now().Unix(), fileExt)
	tempFilePath := filepath.Join(tempDir, uniqueFileName)

	dst, err := os.Create(tempFilePath)
	if err != nil {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInternalError, "创建临时文件失败"))
		return
	}

	if _, err = io.Copy(dst, src); err != nil {
		dst.Close()
		os.Remove(tempFilePath)
		c.JSON(http.StatusOK, types.Error(appErrors.CodeFileUploadSaveFailed, appErrors.ErrFileUploadSaveFailed.Message))
		return
	}
	dst.Close()

	mimeType := inferMimeType(fileExt)

	taskID := uuid.New().String()
	statusKey := task.ReportDownloadStatusKeyPrefix + taskID
	initialStatus := types.DownloadReportStatusResponse{
		Status: "pending",
	}
	statusJSON, _ := json.Marshal(initialStatus)
	ctx := c.Request.Context()
	if err := h.redis.Set(ctx, statusKey, statusJSON, reportDownloadStatusTTL).Err(); err != nil {
		os.Remove(tempFilePath)
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInternalError, "写入任务状态失败"))
		return
	}

	payload := task.ReportUploadPayload{
		TaskID:           taskID,
		TempFilePath:     tempFilePath,
		UniqueFileName:   uniqueFileName,
		MimeType:         mimeType,
		OriginalFileName: file.Filename,
		FileSize:         file.Size,
	}
	if err := h.taskClient.EnqueueReportUpload(ctx, payload); err != nil {
		h.redis.Del(ctx, statusKey)
		os.Remove(tempFilePath)
		c.JSON(http.StatusOK, types.Error(appErrors.CodeDownloadTaskEnqueueFailed, appErrors.ErrDownloadTaskEnqueueFailed.Message))
		return
	}

	c.JSON(http.StatusOK, types.Success(types.DownloadReportTaskResponse{TaskID: taskID}))
}

func inferMimeType(fileExt string) string {
	switch fileExt {
	case ".pdf":
		return "application/pdf"
	case ".doc":
		return "application/msword"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".xls":
		return "application/vnd.ms-excel"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".txt":
		return "text/plain"
	case ".md":
		return "text/markdown"
	default:
		return "application/pdf"
	}
}

// GetDownloadReportStatus 轮询报告上传任务状态
// @Summary      查询报告上传任务状态
// @Description  根据 task_id 查询任务状态与结果（pending/processing/success/failed），success 时返回 download_url 等
// @Tags         下载
// @Produce      json
// @Security     BearerAuth
// @Param        task_id path string true "任务 ID"
// @Success      200 {object} types.Response{data=types.DownloadReportStatusResponse} "任务状态"
// @Failure      404 {object} types.Response "任务不存在或已过期"
// @Router       /v1/report/download/status/{task_id} [get]
func (h *DownloadHandler) GetDownloadReportStatus(c *gin.Context) {
	taskID := c.Param("task_id")
	if taskID == "" {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInvalidParams, "task_id 不能为空"))
		return
	}

	statusKey := task.ReportDownloadStatusKeyPrefix + taskID
	data, err := h.redis.Get(c.Request.Context(), statusKey).Bytes()
	if err != nil {
		if err == redis.Nil {
			c.JSON(http.StatusNotFound, types.Error(appErrors.CodeDownloadTaskNotFound, appErrors.ErrDownloadTaskNotFound.Message))
			return
		}
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInternalError, "查询任务状态失败"))
		return
	}

	var status types.DownloadReportStatusResponse
	if err := json.Unmarshal(data, &status); err != nil {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInternalError, "解析任务状态失败"))
		return
	}

	c.JSON(http.StatusOK, types.Success(status))
}
