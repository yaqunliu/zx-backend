package handler

import (
	"zx-backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Router struct {
	healthHandler               *HealthHandler
	smsLoginHandler             *SMSLoginHandler
	userHandler                 *UserHandler
	stockHandler                *StockHandler
	reportHandler               *ReportHandler
	historyRecordHandler        *HistoryRecordHandler
	qaHandler                   *QAHandler
	marketingOpportunityHandler *MarketingOpportunityHandler
	downloadHandler             *DownloadHandler
}

func NewRouter(
	healthHandler *HealthHandler,
	smsLoginHandler *SMSLoginHandler,
	userHandler *UserHandler,
	stockHandler *StockHandler,
	reportHandler *ReportHandler,
	historyRecordHandler *HistoryRecordHandler,
	qaHandler *QAHandler,
	marketingOpportunityHandler *MarketingOpportunityHandler,
	downloadHandler *DownloadHandler,
) *Router {
	return &Router{
		healthHandler:               healthHandler,
		smsLoginHandler:             smsLoginHandler,
		userHandler:                 userHandler,
		stockHandler:                stockHandler,
		reportHandler:               reportHandler,
		historyRecordHandler:        historyRecordHandler,
		qaHandler:                   qaHandler,
		marketingOpportunityHandler: marketingOpportunityHandler,
		downloadHandler:             downloadHandler,
	}
}

func (r *Router) Setup(mode string) *gin.Engine {
	gin.SetMode(mode)
	router := gin.New()

	router.Use(gin.Recovery())
	router.Use(middleware.RequestID())
	router.Use(middleware.Metrics())
	router.Use(middleware.Logger())
	router.Use(middleware.CORS())

	router.GET("/health", r.healthHandler.HealthCheck)
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Swagger 仅在 debug 和 test 模式下可访问
	if mode == gin.DebugMode || mode == gin.TestMode {
		router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	v1 := router.Group("/v1")
	{
		// 短信登录相关接口（无需认证）
		v1.POST("/sms/send", r.smsLoginHandler.SendCode)
		v1.POST("/sms/login", r.smsLoginHandler.Login)

		// 登出接口（需要认证）
		auth := v1.Group("/auth")
		auth.Use(middleware.Auth())
		{
			auth.POST("/logout", r.smsLoginHandler.Logout)
		}

		// 用户相关接口（需要认证）
		user := v1.Group("/user")
		user.Use(middleware.Auth())
		{
			user.GET("/info", r.userHandler.GetUserInfo)
		}

		// 股票相关接口（需要认证）
		stock := v1.Group("/stock")
		stock.Use(middleware.Auth())
		{
			stock.GET("/search", r.stockHandler.SearchStock)
		}

		// 报告相关接口（需要认证）
		report := v1.Group("/report")
		report.Use(middleware.Auth())
		{
			report.POST("/core-summary", r.reportHandler.CreateCoreSummaryReport)
			report.GET("/core-summary/:id", r.reportHandler.GetCoreSummaryReport)
			report.POST("/deep-research", r.reportHandler.CreateDeepResearchReport)
			report.GET("/deep-research/:id", r.reportHandler.GetDeepResearchReport)
			report.GET("/download/status/:task_id", r.downloadHandler.GetDownloadReportStatus)
			report.POST("/download", r.downloadHandler.DownloadReport)
		}

		// 历史记录相关接口（需要认证）
		history := v1.Group("/history-records")
		history.Use(middleware.Auth())
		{
			history.GET("", r.historyRecordHandler.GetHistoryRecords)
		}

		// 问答相关接口（需要认证）
		qa := v1.Group("/qa")
		qa.Use(middleware.Auth())
		{
			qa.POST("/message", r.qaHandler.SendMessage)
			qa.GET("/conversation/:id", r.qaHandler.GetConversation)
			qa.GET("/conversation/:id/messages", r.qaHandler.GetMessages)
		}

		// 营销机会分析相关接口（需要认证）
		marketingOpportunity := v1.Group("/marketing-opportunity")
		marketingOpportunity.Use(middleware.Auth())
		{
			marketingOpportunity.POST("", r.marketingOpportunityHandler.CreateAnalysis)
			marketingOpportunity.GET("/:id", r.marketingOpportunityHandler.GetAnalysis)
		}
	}

	return router
}
