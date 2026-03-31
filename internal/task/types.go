package task

const (
	// 核心摘要报告任务类型
	TypeCoreSummaryStage1 = "core_summary:stage1"
	TypeCoreSummaryStage2 = "core_summary:stage2"
	TypeCoreSummaryStage3 = "core_summary:stage3"

	// 深度研究报告任务类型
	TypeDeepResearchStage1 = "deep_research:stage1"
	TypeDeepResearchStage2 = "deep_research:stage2"
	TypeDeepResearchStage3 = "deep_research:stage3"
	TypeDeepResearchStage4 = "deep_research:stage4"
	TypeDeepResearchStage5 = "deep_research:stage5"

	// 智能问答任务类型
	TypeQAGenerate = "qa:generate" // QA 消息生成

	// 营销机会分析任务类型（3个阶段）
	TypeMarketingOpportunityStage1 = "marketing_opportunity:stage1" // Stage 1: 识别痛点
	TypeMarketingOpportunityStage2 = "marketing_opportunity:stage2" // Stage 2: 匹配痛点
	TypeMarketingOpportunityStage3 = "marketing_opportunity:stage3" // Stage 3: 生成报告

	// 报告上传 COS 任务类型（异步）
	TypeReportUpload = "report:upload"
)

// Redis key 与 TTL（与 handler 及 report_upload worker 共用）
const (
	ReportDownloadStatusKeyPrefix = "report_download:"
	ReportDownloadStatusTTL       = 3600 // 1 小时（秒）
)
