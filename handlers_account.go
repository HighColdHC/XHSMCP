// Package main 账号管理 API 处理器
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xpzouying/xiaohongshu-mcp/internal/account"
)

// createAccountHandler 创建账号
func (s *AppServer) createAccountHandler(c *gin.Context) {
	var req account.CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST",
			"请求参数错误", err.Error())
		return
	}

	acc, err := s.accountManager.CreateAccount(&req)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "CREATE_ACCOUNT_FAILED",
			"创建账号失败", err.Error())
		return
	}

	respondSuccess(c, acc, "创建账号成功")
}

// listAccountsHandler 获取账号列表
func (s *AppServer) listAccountsHandler(c *gin.Context) {
	accounts, err := s.accountManager.ListAccounts()
	if err != nil {
		respondError(c, http.StatusInternalServerError, "LIST_ACCOUNTS_FAILED",
			"获取账号列表失败", err.Error())
		return
	}

	respondSuccess(c, accounts, "获取账号列表成功")
}

// getAccountHandler 获取账号详情
func (s *AppServer) getAccountHandler(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		respondError(c, http.StatusBadRequest, "MISSING_ID",
			"缺少账号ID", nil)
		return
	}

	acc, err := s.accountManager.GetAccount(id)
	if err != nil {
		respondError(c, http.StatusNotFound, "ACCOUNT_NOT_FOUND",
			"账号不存在", err.Error())
		return
	}

	respondSuccess(c, acc, "获取账号成功")
}

// updateAccountHandler 更新账号
func (s *AppServer) updateAccountHandler(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		respondError(c, http.StatusBadRequest, "MISSING_ID",
			"缺少账号ID", nil)
		return
	}

	var req account.UpdateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST",
			"请求参数错误", err.Error())
		return
	}

	acc, err := s.accountManager.UpdateAccount(id, &req)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "UPDATE_ACCOUNT_FAILED",
			"更新账号失败", err.Error())
		return
	}

	respondSuccess(c, acc, "更新账号成功")
}

// deleteAccountHandler 删除账号
func (s *AppServer) deleteAccountHandler(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		respondError(c, http.StatusBadRequest, "MISSING_ID",
			"缺少账号ID", nil)
		return
	}

	if err := s.accountManager.DeleteAccount(id); err != nil {
		respondError(c, http.StatusInternalServerError, "DELETE_ACCOUNT_FAILED",
			"删除账号失败", err.Error())
		return
	}

	respondSuccess(c, nil, "删除账号成功")
}

// getAccountLoginQRHandler 获取账号登录二维码
func (s *AppServer) getAccountLoginQRHandler(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		respondError(c, http.StatusBadRequest, "MISSING_ID",
			"缺少账号ID", nil)
		return
	}

	qr, err := s.accountManager.GetLoginQRCode(id)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "GET_QR_CODE_FAILED",
			"获取登录二维码失败", err.Error())
		return
	}

	respondSuccess(c, qr, "获取登录二维码成功")
}

// bindAccountProxyHandler 绑定代理到账号
func (s *AppServer) bindAccountProxyHandler(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		respondError(c, http.StatusBadRequest, "MISSING_ID",
			"缺少账号ID", nil)
		return
	}

	var req account.BindProxyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST",
			"请求参数错误", err.Error())
		return
	}

	if err := s.accountManager.BindProxy(id, req.ProxyID); err != nil {
		respondError(c, http.StatusInternalServerError, "BIND_PROXY_FAILED",
			"绑定代理失败", err.Error())
		return
	}

	respondSuccess(c, nil, "绑定代理成功")
}

// unbindAccountProxyHandler 解绑账号代理
func (s *AppServer) unbindAccountProxyHandler(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		respondError(c, http.StatusBadRequest, "MISSING_ID",
			"缺少账号ID", nil)
		return
	}

	if err := s.accountManager.UnbindProxy(id); err != nil {
		respondError(c, http.StatusInternalServerError, "UNBIND_PROXY_FAILED",
			"解绑代理失败", err.Error())
		return
	}

	respondSuccess(c, nil, "解绑代理成功")
}

// getAccountStatsHandler 获取账号统计
func (s *AppServer) getAccountStatsHandler(c *gin.Context) {
	stats, err := s.accountManager.GetStats()
	if err != nil {
		respondError(c, http.StatusInternalServerError, "GET_STATS_FAILED",
			"获取统计数据失败", err.Error())
		return
	}

	respondSuccess(c, stats, "获取统计数据成功")
}
