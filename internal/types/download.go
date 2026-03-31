package types

// DownloadReportResponse 下载报告响应（同步接口遗留，轮询使用 DownloadReportStatusResponse）
type DownloadReportResponse struct {
	DownloadURL string `json:"download_url"` // 下载链接
	FileName    string `json:"file_name"`    // 文件名
	FileSize    int64  `json:"file_size"`    // 文件大小（字节）
	UploadTime  string `json:"upload_time"`  // 上传时间
}

// DownloadReportTaskResponse 上传报告异步接口立即返回
type DownloadReportTaskResponse struct {
	TaskID string `json:"task_id"` // 任务 ID，用于轮询状态
}

// DownloadReportStatusResponse 轮询任务状态返回
type DownloadReportStatusResponse struct {
	Status       string `json:"status"`         // pending | processing | success | failed
	DownloadURL  string `json:"download_url"`  // 成功时的下载链接
	FileName     string `json:"file_name"`      // 原始文件名
	FileSize     int64  `json:"file_size"`     // 文件大小（字节）
	UploadTime   string `json:"upload_time"`   // 上传完成时间
	ErrorMessage string `json:"error_message"` // 失败时的错误信息
}
