// Package main 代理管理 API 处理器
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xpzouying/xiaohongshu-mcp/internal/proxy"
)

// createProxyHandler 创建代理
func (s *AppServer) createProxyHandler(c *gin.Context) {
	var req proxy.CreateProxyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST",
			"请求参数错误", err.Error())
		return
	}

	p, err := s.proxyManager.CreateProxy(&req)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "CREATE_PROXY_FAILED",
			"创建代理失败", err.Error())
		return
	}

	respondSuccess(c, p, "创建代理成功")
}

// listProxiesHandler 获取代理列表
func (s *AppServer) listProxiesHandler(c *gin.Context) {
	proxies, err := s.proxyManager.ListProxies()
	if err != nil {
		respondError(c, http.StatusInternalServerError, "LIST_PROXIES_FAILED",
			"获取代理列表失败", err.Error())
		return
	}

	respondSuccess(c, proxies, "获取代理列表成功")
}

// getProxyHandler 获取代理详情
func (s *AppServer) getProxyHandler(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		respondError(c, http.StatusBadRequest, "MISSING_ID",
			"缺少代理ID", nil)
		return
	}

	p, err := s.proxyManager.GetProxy(id)
	if err != nil {
		respondError(c, http.StatusNotFound, "PROXY_NOT_FOUND",
			"代理不存在", err.Error())
		return
	}

	respondSuccess(c, p, "获取代理成功")
}

// updateProxyHandler 更新代理
func (s *AppServer) updateProxyHandler(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		respondError(c, http.StatusBadRequest, "MISSING_ID",
			"缺少代理ID", nil)
		return
	}

	var req proxy.UpdateProxyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST",
			"请求参数错误", err.Error())
		return
	}

	p, err := s.proxyManager.UpdateProxy(id, &req)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "UPDATE_PROXY_FAILED",
			"更新代理失败", err.Error())
		return
	}

	respondSuccess(c, p, "更新代理成功")
}

// deleteProxyHandler 删除代理
func (s *AppServer) deleteProxyHandler(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		respondError(c, http.StatusBadRequest, "MISSING_ID",
			"缺少代理ID", nil)
		return
	}

	if err := s.proxyManager.DeleteProxy(id); err != nil {
		respondError(c, http.StatusInternalServerError, "DELETE_PROXY_FAILED",
			"删除代理失败", err.Error())
		return
	}

	respondSuccess(c, nil, "删除代理成功")
}

// getProxyStatsHandler 获取代理统计
func (s *AppServer) getProxyStatsHandler(c *gin.Context) {
	stats, err := s.proxyManager.GetStats()
	if err != nil {
		respondError(c, http.StatusInternalServerError, "GET_STATS_FAILED",
			"获取统计数据失败", err.Error())
		return
	}

	respondSuccess(c, stats, "获取统计数据成功")
}

// generateFingerprintHandler 生成浏览器指纹
func (s *AppServer) generateFingerprintHandler(c *gin.Context) {
	accountID := c.Query("account_id")
	if accountID == "" {
		// 没有指定账号，生成随机指纹
		fingerprint := proxy.GenerateFingerprint(proxy.DefaultFingerprintConfig)
		respondSuccess(c, fingerprint, "生成指纹成功")
		return
	}

	// 为指定账号生成指纹（账号绑定，保持一致）
	fingerprint := s.proxyManager.GenerateFingerprintForAccount(accountID)
	respondSuccess(c, fingerprint, "生成指纹成功")
}
