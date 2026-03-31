package task

import (
	"context"
	"zx-backend/internal/logger"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

// Server Asynq任务服务器
type Server struct {
	server      *asynq.Server
	mux         *asynq.ServeMux
	concurrency int
}

// ServerConfig 服务器配置
type ServerConfig struct {
	RedisAddr     string
	RedisPassword string
	RedisDB       int
	Concurrency   int
}

// NewServer 创建任务服务器
func NewServer(cfg ServerConfig) *Server {
	// 创建Asynq服务器
	srv := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr:     cfg.RedisAddr,
			Password: cfg.RedisPassword,
			DB:       cfg.RedisDB,
		},
		asynq.Config{
			// 并发处理任务数，建议设置为4
			Concurrency: cfg.Concurrency,
			// 队列优先级配置
			Queues: map[string]int{
				"qa":                    8,
				"core_summary":          6,
				"deep_research":         6,
				"marketing_opportunity": 6,
				"report_upload":         5,
				"default":               3,
			},
			// 错误处理函数
			ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, task *asynq.Task, err error) {
				logger.WorkerError("Task processing failed",
					zap.String("type", task.Type()),
					zap.Error(err))
			}),
			// 日志记录
			Logger: NewAsynqLogger(),
		},
	)

	// 创建多路复用器
	mux := asynq.NewServeMux()

	return &Server{
		server:      srv,
		mux:         mux,
		concurrency: cfg.Concurrency,
	}
}

// RegisterHandler 注册任务处理器
func (s *Server) RegisterHandler(pattern string, handler func(context.Context, *asynq.Task) error) {
	s.mux.HandleFunc(pattern, handler)
}

// Start 启动服务器
func (s *Server) Start() error {
	logger.WorkerInfo("Starting task server",
		zap.Int("concurrency", s.concurrency))

	if err := s.server.Start(s.mux); err != nil {
		logger.WorkerError("Failed to start task server", zap.Error(err))
		return err
	}

	logger.WorkerInfo("Task server started successfully")
	return nil
}

// Stop 停止服务器
func (s *Server) Stop() {
	logger.WorkerInfo("Stopping task server")
	s.server.Shutdown()
	logger.WorkerInfo("Task server stopped")
}

// AsynqLogger Asynq日志适配器
type AsynqLogger struct{}

// NewAsynqLogger 创建日志适配器
func NewAsynqLogger() *AsynqLogger {
	return &AsynqLogger{}
}

func (l *AsynqLogger) Debug(args ...interface{}) {
	logger.WorkerDebug("asynq", zap.Any("args", args))
}

func (l *AsynqLogger) Info(args ...interface{}) {
	logger.WorkerInfo("asynq", zap.Any("args", args))
}

func (l *AsynqLogger) Warn(args ...interface{}) {
	logger.WorkerWarn("asynq", zap.Any("args", args))
}

func (l *AsynqLogger) Error(args ...interface{}) {
	logger.WorkerError("asynq", zap.Any("args", args))
}

func (l *AsynqLogger) Fatal(args ...interface{}) {
	logger.WorkerFatal("asynq", zap.Any("args", args))
}
