package task

// CoreSummaryPayload 核心摘要报告任务的payload
type CoreSummaryPayload struct {
	ReportUUID string `json:"report_uuid"` // 报告UUID
	StockCode  string `json:"stock_code"`  // 股票代码
	StockName  string `json:"stock_name"`  // 股票名称
	Stage      Stage  `json:"stage"`       // 当前阶段
}

// GetReportUUID 实现 ReportPayload 接口
func (p *CoreSummaryPayload) GetReportUUID() string {
	return p.ReportUUID
}

// GetStockCode 实现 ReportPayload 接口
func (p *CoreSummaryPayload) GetStockCode() string {
	return p.StockCode
}

// GetStage 实现 ReportPayload 接口
func (p *CoreSummaryPayload) GetStage() Stage {
	return p.Stage
}

// SetStage 实现 ReportPayload 接口
func (p *CoreSummaryPayload) SetStage(stage Stage) {
	p.Stage = stage
}

// DeepResearchPayload 深度研究报告任务的payload
type DeepResearchPayload struct {
	ReportUUID string `json:"report_uuid"` // 报告UUID
	StockCode  string `json:"stock_code"`  // 股票代码
	StockName  string `json:"stock_name"`  // 股票名称
	Stage      Stage  `json:"stage"`       // 当前阶段
}

// GetReportUUID 实现 ReportPayload 接口
func (p *DeepResearchPayload) GetReportUUID() string {
	return p.ReportUUID
}

// GetStockCode 实现 ReportPayload 接口
func (p *DeepResearchPayload) GetStockCode() string {
	return p.StockCode
}

// GetStage 实现 ReportPayload 接口
func (p *DeepResearchPayload) GetStage() Stage {
	return p.Stage
}

// SetStage 实现 ReportPayload 接口
func (p *DeepResearchPayload) SetStage(stage Stage) {
	p.Stage = stage
}

// QAPayload 智能问答消息生成任务的payload
type QAPayload struct {
	ConversationID string `json:"conversation_id"` // 对话UUID
	MessageID      uint   `json:"message_id"`      // 消息ID
}

// MarketingOpportunityPayload 营销机会分析任务的payload
type MarketingOpportunityPayload struct {
	AnalysisID string `json:"analysis_id"` // 分析UUID
	UserUUID   string `json:"user_uuid"`   // 用户UUID
	StockCode  string `json:"stock_code"`  // 股票代码
	StockName  string `json:"stock_name"`  // 股票名称
	Stage      int    `json:"stage"`       // 阶段编号
}

// GetReportUUID 实现 ReportPayload 接口 (使用 AnalysisID)
func (p *MarketingOpportunityPayload) GetReportUUID() string {
	return p.AnalysisID
}

// GetStockCode 实现 ReportPayload 接口
func (p *MarketingOpportunityPayload) GetStockCode() string {
	return p.StockCode
}

// GetStage 实现 ReportPayload 接口 (转换 int 到 Stage)
func (p *MarketingOpportunityPayload) GetStage() Stage {
	return Stage(p.Stage)
}

// SetStage 实现 ReportPayload 接口 (转换 Stage 到 int)
func (p *MarketingOpportunityPayload) SetStage(stage Stage) {
	p.Stage = int(stage)
}

// ReportUploadPayload 报告上传 COS 任务的 payload
type ReportUploadPayload struct {
	TaskID           string `json:"task_id"`            // 与 Redis report_download:{task_id} 一致
	TempFilePath     string `json:"temp_file_path"`     // 临时文件路径（同机或共享存储）
	UniqueFileName   string `json:"unique_file_name"`   // COS 存储文件名
	MimeType         string `json:"mime_type"`          // MIME 类型
	OriginalFileName string `json:"original_file_name"` // 原始文件名（返回给前端）
	FileSize         int64  `json:"file_size"`          // 文件大小（字节）
}
