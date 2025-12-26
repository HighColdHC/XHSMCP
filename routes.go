package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// setupRoutes 设置路由配置
func setupRoutes(appServer *AppServer) *gin.Engine {
	// 设置 Gin 模式
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// 添加中间件
	router.Use(errorHandlingMiddleware())
	router.Use(corsMiddleware())

	// 健康检查
	router.GET("/health", healthHandler)

	// MCP 端点 - 使用官方 SDK 的 Streamable HTTP Handler
	mcpHandler := mcp.NewStreamableHTTPHandler(
		func(r *http.Request) *mcp.Server {
			return appServer.mcpServer
		},
		&mcp.StreamableHTTPOptions{
			JSONResponse: true, // 支持 JSON 响应
		},
	)
	router.Any("/mcp", gin.WrapH(mcpHandler))
	router.Any("/mcp/*path", gin.WrapH(mcpHandler))

	// API 路由组
	api := router.Group("/api/v1")
	{
		// 登录相关
		api.GET("/login/status", appServer.checkLoginStatusHandler)
		api.GET("/login/qrcode", appServer.getLoginQrcodeHandler)
		api.DELETE("/login/cookies", appServer.deleteCookiesHandler)

		// 账号管理
		accounts := api.Group("/accounts")
		{
			accounts.POST("", appServer.createAccountHandler)
			accounts.GET("", appServer.listAccountsHandler)
			accounts.GET("/stats", appServer.getAccountStatsHandler)
			accounts.GET("/:id", appServer.getAccountHandler)
			accounts.PUT("/:id", appServer.updateAccountHandler)
			accounts.DELETE("/:id", appServer.deleteAccountHandler)
			accounts.POST("/:id/login", appServer.getAccountLoginQRHandler)
			accounts.PUT("/:id/proxy", appServer.bindAccountProxyHandler)
			accounts.DELETE("/:id/proxy", appServer.unbindAccountProxyHandler)
		}

		// 代理管理
		proxies := api.Group("/proxies")
		{
			proxies.POST("", appServer.createProxyHandler)
			proxies.GET("", appServer.listProxiesHandler)
			proxies.GET("/stats", appServer.getProxyStatsHandler)
			proxies.GET("/:id", appServer.getProxyHandler)
			proxies.PUT("/:id", appServer.updateProxyHandler)
			proxies.DELETE("/:id", appServer.deleteProxyHandler)
		}

		// 指纹管理
		api.GET("/fingerprint/generate", appServer.generateFingerprintHandler)

		// 发布相关
		api.POST("/publish", appServer.publishHandler)
		api.POST("/publish_scheduled", appServer.publishScheduledHandler)
		api.POST("/publish_video", appServer.publishVideoHandler)

		// Feed 相关
		api.GET("/feeds/list", appServer.listFeedsHandler)
		api.GET("/feeds/search", appServer.searchFeedsHandler)
		api.POST("/feeds/search", appServer.searchFeedsHandler)
		api.POST("/feeds/detail", appServer.getFeedDetailHandler)
		api.POST("/feeds/comment", appServer.postCommentHandler)
		api.POST("/feeds/comment/reply", appServer.replyCommentHandler)

		// 用户相关
		api.POST("/user/profile", appServer.userProfileHandler)
		api.GET("/user/me", appServer.myProfileHandler)
	}

	return router
}
