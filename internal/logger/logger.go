package logger

import (
	"os"
	"zx-backend/config"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	appLogger    *zap.Logger // 应用启动日志
	apiLogger    *zap.Logger // API 请求日志
	workerLogger *zap.Logger // Worker 任务日志
)

// LoggerType 日志类型
type LoggerType int

const (
	TypeApp LoggerType = iota
	TypeAPI
	TypeWorker
)

// InitLogger 初始化所有日志器
func InitLogger(cfg *config.LoggerConfig) error {
	if err := os.MkdirAll("logs", 0755); err != nil {
		return err
	}

	level := parseLogLevel(cfg.Level)

	// 初始化应用日志
	appLogger = createLogger(cfg.AppFilePath, cfg, level, true)

	// 初始化 API 日志
	apiLogger = createLogger(cfg.APIFilePath, cfg, level, true)

	// 初始化 Worker 日志
	workerLogger = createLogger(cfg.WorkerFilePath, cfg, level, true)

	return nil
}

// createLogger 创建单个日志器
func createLogger(filePath string, cfg *config.LoggerConfig, level zapcore.Level, useConsoleEncoder bool) *zap.Logger {
	writer := &lumberjack.Logger{
		Filename:   filePath,
		MaxSize:    cfg.MaxSize,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,
		Compress:   cfg.Compress,
	}

	// 配置编码器
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalColorLevelEncoder, // 彩色日志等级
		EncodeTime:     zapcore.ISO8601TimeEncoder,       // ISO8601 时间格式
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder, // 短路径调用者信息
	}

	// 选择编码器：Console 更易读，支持多行
	var encoder zapcore.Encoder
	if useConsoleEncoder {
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	} else {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	}

	// 文件和控制台都输出
	core := zapcore.NewCore(
		encoder,
		zapcore.NewMultiWriteSyncer(zapcore.AddSync(writer), zapcore.AddSync(os.Stdout)),
		level,
	)

	return zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1), zap.AddStacktrace(zapcore.ErrorLevel))
}

// parseLogLevel 解析日志级别
func parseLogLevel(levelStr string) zapcore.Level {
	switch levelStr {
	case "debug":
		return zapcore.DebugLevel
	case "warn":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	default:
		return zapcore.InfoLevel
	}
}

// getLogger 根据类型获取对应的日志器
func getLogger(loggerType LoggerType) *zap.Logger {
	switch loggerType {
	case TypeAPI:
		return apiLogger
	case TypeWorker:
		return workerLogger
	default:
		return appLogger
	}
}

// ========== App 日志方法（默认） ==========

func Info(msg string, fields ...zap.Field) {
	appLogger.Info(msg, fields...)
}

func Debug(msg string, fields ...zap.Field) {
	appLogger.Debug(msg, fields...)
}

func Warn(msg string, fields ...zap.Field) {
	appLogger.Warn(msg, fields...)
}

func Error(msg string, fields ...zap.Field) {
	appLogger.Error(msg, fields...)
}

func Fatal(msg string, fields ...zap.Field) {
	appLogger.Fatal(msg, fields...)
}

func Fatalf(msg string, err error) {
	appLogger.Fatal(msg, zap.Error(err))
}

func Sync() {
	if appLogger != nil {
		appLogger.Sync()
	}
	if apiLogger != nil {
		apiLogger.Sync()
	}
	if workerLogger != nil {
		workerLogger.Sync()
	}
}

// ========== API 日志方法 ==========

func APIInfo(msg string, fields ...zap.Field) {
	apiLogger.Info(msg, fields...)
}

func APIDebug(msg string, fields ...zap.Field) {
	apiLogger.Debug(msg, fields...)
}

func APIWarn(msg string, fields ...zap.Field) {
	apiLogger.Warn(msg, fields...)
}

func APIError(msg string, fields ...zap.Field) {
	apiLogger.Error(msg, fields...)
}

// ========== Worker 日志方法 ==========

func WorkerInfo(msg string, fields ...zap.Field) {
	workerLogger.Info(msg, fields...)
}

func WorkerDebug(msg string, fields ...zap.Field) {
	workerLogger.Debug(msg, fields...)
}

func WorkerWarn(msg string, fields ...zap.Field) {
	workerLogger.Warn(msg, fields...)
}

func WorkerError(msg string, fields ...zap.Field) {
	workerLogger.Error(msg, fields...)
}

func WorkerFatal(msg string, fields ...zap.Field) {
	workerLogger.Fatal(msg, fields...)
}

// getRequestID 从 gin.Context 中提取 request_id
func getRequestID(c *gin.Context) string {
	if c == nil {
		return ""
	}
	if requestID, exists := c.Get("request_id"); exists {
		if id, ok := requestID.(string); ok {
			return id
		}
	}
	return ""
}

// withRequestID 在字段列表前添加 request_id 字段
func withRequestID(c *gin.Context, fields []zap.Field) []zap.Field {
	requestID := getRequestID(c)
	if requestID != "" {
		return append([]zap.Field{zap.String("request_id", requestID)}, fields...)
	}
	return fields
}

// ========== Context 日志方法（用于 API 请求） ==========

// InfoCtx 带 context 的 Info 日志
func InfoCtx(c *gin.Context, msg string, fields ...zap.Field) {
	apiLogger.Info(msg, withRequestID(c, fields)...)
}

// DebugCtx 带 context 的 Debug 日志
func DebugCtx(c *gin.Context, msg string, fields ...zap.Field) {
	apiLogger.Debug(msg, withRequestID(c, fields)...)
}

// WarnCtx 带 context 的 Warn 日志
func WarnCtx(c *gin.Context, msg string, fields ...zap.Field) {
	apiLogger.Warn(msg, withRequestID(c, fields)...)
}

// ErrorCtx 带 context 的 Error 日志
func ErrorCtx(c *gin.Context, msg string, fields ...zap.Field) {
	apiLogger.Error(msg, withRequestID(c, fields)...)
}
