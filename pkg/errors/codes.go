package errors

// 错误码定义（6位数，按业务模块分段）
// 100000-199999: 通用系统错误
// 200000-299999: 用户业务相关（用户信息、短信验证码、登录认证等）
// 300000-399999: 业务功能模块（股票、报告、问答、营销机会等）
const (
	// 通用系统错误 100000-199999
	CodeSuccess       = 0
	CodeInvalidParams = 100000
	CodeInternalError = 100001
	CodeDatabaseError = 100002

	// 用户业务相关错误 200000-299999
	// 用户基础信息 200000-200099
	CodeUserNotFound      = 200000
	CodeUserNotRegistered = 200001
	CodeUserCreateFailed  = 200002
	CodeUserQueryFailed   = 200003
	CodeUserUpdateFailed  = 200004

	// 短信验证码 200100-200199
	CodeSMSPhoneEmpty           = 200100
	CodeSMSCodeExists           = 200101
	CodeSMSSendFailed           = 200102
	CodeSMSCodeNotFound         = 200103
	CodeSMSCodeInvalid          = 200104
	CodeSMSCodeMarkUsedFailed   = 200105
	CodeSMSCodeQueryFailed      = 200106

	// 认证相关 200200-200299
	CodeTokenGenerateFailed  = 200200
	CodeTokenMissing         = 200201
	CodeTokenInvalid         = 200202
	CodeTokenExpired         = 200203
	CodeUnauthorized         = 200204
	CodeLoginStateSaveFailed = 200205

	// 业务功能模块错误 300000-399999
	// 股票相关 300000-300099
	CodeStockNotFound        = 300000
	CodeStockQueryFailed     = 300001
	CodeStockParseFailed     = 300002
	CodeSearchQueryTooShort  = 300003

	// 报告相关 300100-300199
	CodeReportNotFound           = 300100
	CodeReportQueryFailed        = 300101
	CodeReportCreateFailed       = 300102
	CodeReportDetailQueryFailed  = 300103
	CodeReportStageCreateFailed  = 300104
	CodeReportTaskEnqueueFailed  = 300105

	// 历史记录相关 300200-300299
	CodeHistoryRecordQueryFailed  = 300200
	CodeHistoryRecordCreateFailed = 300201

	// 问答相关 300300-300399
	CodeQAConversationNotFound      = 300300
	CodeQAUnauthorized              = 300301
	CodeQAConversationCreateFailed  = 300302
	CodeQAMessageCreateFailed       = 300303
	CodeQAMessageQueryFailed        = 300304
	CodeQATaskEnqueueFailed         = 300305

	// 营销机会分析相关 300400-300499
	CodeMarketingAnalysisNotFound      = 300400
	CodeMarketingAnalysisQueryFailed   = 300401
	CodeMarketingAnalysisCreateFailed  = 300402
	CodeMarketingStageCreateFailed     = 300403
	CodeMarketingTaskEnqueueFailed     = 300404

	// 文件下载相关 300500-300599
	CodeFileUploadMissing      = 300500
	CodeFileUploadTooLarge     = 300501
	CodeFileUploadReadFailed   = 300502
	CodeFileUploadSaveFailed   = 300503
	CodeFileUploadToS3Failed   = 300504
	CodeDownloadTaskNotFound   = 300505 // 任务不存在或已过期
	CodeDownloadTaskEnqueueFailed = 300506 // 报告上传任务入队失败
)

// 预定义错误
var (
	// 通用系统错误
	ErrInvalidParams = New(CodeInvalidParams, "INVALID_PARAMS", "参数错误", "Invalid parameters")
	ErrInternalError = New(CodeInternalError, "INTERNAL_ERROR", "内部错误", "Internal error")
	ErrDatabaseError = New(CodeDatabaseError, "DATABASE_ERROR", "数据库错误", "Database error")

	// 用户基础信息错误
	ErrUserNotFound      = New(CodeUserNotFound, "USER_NOT_FOUND", "用户不存在", "User not found")
	ErrUserNotRegistered = New(CodeUserNotRegistered, "USER_NOT_REGISTERED", "该手机号尚未注册", "Phone number not registered")
	ErrUserCreateFailed  = New(CodeUserCreateFailed, "USER_CREATE_FAILED", "用户创建失败", "Failed to create user")
	ErrUserQueryFailed   = New(CodeUserQueryFailed, "USER_QUERY_FAILED", "用户查询失败", "Failed to query user")
	ErrUserUpdateFailed  = New(CodeUserUpdateFailed, "USER_UPDATE_FAILED", "用户更新失败", "Failed to update user")

	// 短信验证码错误
	ErrSMSPhoneEmpty         = New(CodeSMSPhoneEmpty, "SMS_PHONE_EMPTY", "手机号不能为空", "Phone number cannot be empty")
	ErrSMSCodeExists         = New(CodeSMSCodeExists, "SMS_CODE_EXISTS", "验证码已发送，请稍后再试", "SMS code already sent, please try again later")
	ErrSMSSendFailed         = New(CodeSMSSendFailed, "SMS_SEND_FAILED", "验证码发送失败", "Failed to send SMS code")
	ErrSMSCodeNotFound       = New(CodeSMSCodeNotFound, "SMS_CODE_NOT_FOUND", "验证码不存在或已过期", "SMS code not found or expired")
	ErrSMSCodeInvalid        = New(CodeSMSCodeInvalid, "SMS_CODE_INVALID", "验证码错误", "Invalid SMS code")
	ErrSMSCodeMarkUsedFailed = New(CodeSMSCodeMarkUsedFailed, "SMS_CODE_MARK_USED_FAILED", "验证码使用失败", "Failed to mark SMS code as used")
	ErrSMSCodeQueryFailed    = New(CodeSMSCodeQueryFailed, "SMS_CODE_QUERY_FAILED", "验证码查询失败", "Failed to query SMS code")

	// 认证相关错误
	ErrTokenGenerateFailed  = New(CodeTokenGenerateFailed, "TOKEN_GENERATE_FAILED", "token 生成失败", "Failed to generate token")
	ErrTokenMissing         = New(CodeTokenMissing, "TOKEN_MISSING", "缺少 token", "Token missing")
	ErrTokenInvalid         = New(CodeTokenInvalid, "TOKEN_INVALID", "token 无效", "Invalid token")
	ErrTokenExpired         = New(CodeTokenExpired, "TOKEN_EXPIRED", "token 已过期", "Token expired")
	ErrUnauthorized         = New(CodeUnauthorized, "UNAUTHORIZED", "未授权访问", "Unauthorized access")
	ErrLoginStateSaveFailed = New(CodeLoginStateSaveFailed, "LOGIN_STATE_SAVE_FAILED", "登录状态保存失败", "Failed to save login state")

	// 股票相关错误
	ErrStockNotFound       = New(CodeStockNotFound, "STOCK_NOT_FOUND", "股票代码不存在", "Stock code not found")
	ErrStockQueryFailed    = New(CodeStockQueryFailed, "STOCK_QUERY_FAILED", "查询股票信息失败", "Failed to query stock")
	ErrStockParseFailed    = New(CodeStockParseFailed, "STOCK_PARSE_FAILED", "解析股票信息失败", "Failed to parse stock data")
	ErrSearchQueryTooShort = New(CodeSearchQueryTooShort, "SEARCH_QUERY_TOO_SHORT", "搜索关键词至少需要2个字符", "Search query must be at least 2 characters")

	// 报告相关错误
	ErrReportNotFound          = New(CodeReportNotFound, "REPORT_NOT_FOUND", "报告不存在", "Report not found")
	ErrReportQueryFailed       = New(CodeReportQueryFailed, "REPORT_QUERY_FAILED", "查询报告失败", "Failed to query report")
	ErrReportCreateFailed      = New(CodeReportCreateFailed, "REPORT_CREATE_FAILED", "创建报告失败", "Failed to create report")
	ErrReportDetailQueryFailed = New(CodeReportDetailQueryFailed, "REPORT_DETAIL_QUERY_FAILED", "查询报告详情失败", "Failed to query report detail")
	ErrReportStageCreateFailed = New(CodeReportStageCreateFailed, "REPORT_STAGE_CREATE_FAILED", "创建报告阶段失败", "Failed to create report stage")
	ErrReportTaskEnqueueFailed = New(CodeReportTaskEnqueueFailed, "REPORT_TASK_ENQUEUE_FAILED", "启动报告生成任务失败", "Failed to enqueue report task")

	// 历史记录相关错误
	ErrHistoryRecordQueryFailed  = New(CodeHistoryRecordQueryFailed, "HISTORY_RECORD_QUERY_FAILED", "查询历史记录失败", "Failed to query history record")
	ErrHistoryRecordCreateFailed = New(CodeHistoryRecordCreateFailed, "HISTORY_RECORD_CREATE_FAILED", "创建历史记录失败", "Failed to create history record")

	// 问答相关错误
	ErrQAConversationNotFound      = New(CodeQAConversationNotFound, "QA_CONVERSATION_NOT_FOUND", "对话不存在", "Conversation not found")
	ErrQAUnauthorized              = New(CodeQAUnauthorized, "QA_UNAUTHORIZED", "未授权访问对话", "Unauthorized access to conversation")
	ErrQAConversationCreateFailed  = New(CodeQAConversationCreateFailed, "QA_CONVERSATION_CREATE_FAILED", "创建对话失败", "Failed to create conversation")
	ErrQAMessageCreateFailed       = New(CodeQAMessageCreateFailed, "QA_MESSAGE_CREATE_FAILED", "创建消息失败", "Failed to create message")
	ErrQAMessageQueryFailed        = New(CodeQAMessageQueryFailed, "QA_MESSAGE_QUERY_FAILED", "查询消息失败", "Failed to query messages")
	ErrQATaskEnqueueFailed         = New(CodeQATaskEnqueueFailed, "QA_TASK_ENQUEUE_FAILED", "启动问答任务失败", "Failed to enqueue QA task")

	// 营销机会分析相关错误
	ErrMarketingAnalysisNotFound      = New(CodeMarketingAnalysisNotFound, "MARKETING_ANALYSIS_NOT_FOUND", "分析记录不存在", "Analysis not found")
	ErrMarketingAnalysisQueryFailed   = New(CodeMarketingAnalysisQueryFailed, "MARKETING_ANALYSIS_QUERY_FAILED", "查询分析失败", "Failed to query analysis")
	ErrMarketingAnalysisCreateFailed  = New(CodeMarketingAnalysisCreateFailed, "MARKETING_ANALYSIS_CREATE_FAILED", "创建分析失败", "Failed to create analysis")
	ErrMarketingStageCreateFailed     = New(CodeMarketingStageCreateFailed, "MARKETING_STAGE_CREATE_FAILED", "创建分析阶段失败", "Failed to create analysis stage")
	ErrMarketingTaskEnqueueFailed     = New(CodeMarketingTaskEnqueueFailed, "MARKETING_TASK_ENQUEUE_FAILED", "启动营销分析任务失败", "Failed to enqueue marketing task")

	// 文件下载相关错误
	ErrFileUploadMissing        = New(CodeFileUploadMissing, "FILE_UPLOAD_MISSING", "文件参数缺失或格式错误", "File parameter missing or invalid format")
	ErrFileUploadTooLarge       = New(CodeFileUploadTooLarge, "FILE_UPLOAD_TOO_LARGE", "文件大小超过限制", "File size exceeds limit")
	ErrFileUploadReadFailed     = New(CodeFileUploadReadFailed, "FILE_UPLOAD_READ_FAILED", "无法读取上传的文件", "Failed to read uploaded file")
	ErrFileUploadSaveFailed     = New(CodeFileUploadSaveFailed, "FILE_UPLOAD_SAVE_FAILED", "保存文件失败", "Failed to save file")
	ErrFileUploadToS3Failed     = New(CodeFileUploadToS3Failed, "FILE_UPLOAD_TO_S3_FAILED", "上传文件到云存储失败", "Failed to upload file to cloud storage")
	ErrDownloadTaskNotFound     = New(CodeDownloadTaskNotFound, "DOWNLOAD_TASK_NOT_FOUND", "任务不存在或已过期", "Task not found or expired")
	ErrDownloadTaskEnqueueFailed = New(CodeDownloadTaskEnqueueFailed, "DOWNLOAD_TASK_ENQUEUE_FAILED", "报告上传任务入队失败", "Failed to enqueue report upload task")
)
