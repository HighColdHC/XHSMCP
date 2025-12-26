package main

import (
	"flag"
	"os"

	"github.com/sirupsen/logrus"
	"github.com/xpzouying/xiaohongshu-mcp/configs"
	"github.com/xpzouying/xiaohongshu-mcp/internal/account"
	"github.com/xpzouying/xiaohongshu-mcp/internal/db"
	"github.com/xpzouying/xiaohongshu-mcp/internal/proxy"
)

func main() {
	var (
		headless bool
		binPath  string // 浏览器二进制文件路径
		port     string
	)
	flag.BoolVar(&headless, "headless", true, "是否无头模式")
	flag.StringVar(&binPath, "bin", "", "浏览器二进制文件路径")
	flag.StringVar(&port, "port", ":18060", "端口")
	flag.Parse()

	if len(binPath) == 0 {
		binPath = os.Getenv("ROD_BROWSER_BIN")
	}

	configs.InitHeadless(headless)
	configs.SetBinPath(binPath)

	// 初始化数据库
	database, err := db.GetDB()
	if err != nil {
		logrus.Fatalf("初始化数据库失败: %v", err)
	}
	logrus.Info("数据库初始化成功")

	// 初始化账号管理器
	accountRepo := account.NewRepository(database)
	accountManager := account.NewManager(accountRepo, "data/accounts")

	// 初始化代理管理器
	proxyRepo := proxy.NewRepository(database)
	proxyManager := proxy.NewManager(proxyRepo)

	// 初始化小红书服务
	xiaohongshuService := NewXiaohongshuService()

	// 创建并启动应用服务器
	appServer := NewAppServer(xiaohongshuService, accountManager, proxyManager)
	if err := appServer.Start(port); err != nil {
		logrus.Fatalf("failed to run server: %v", err)
	}
}
