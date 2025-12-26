# XHSMCP 项目开发规范

## 一、开发流程规范

### 1. 分支管理
- 所有 feature 变更必须使用分支开发
- 分支命名规范：
  - `feat/功能名` - 新功能
  - `fix/问题描述` - Bug 修复
  - `refactor/模块名` - 重构
- 一个分支只解决一组明确的问题

### 2. 代码提交
- 提交前必须格式化 Go 源码文件：`go fmt ./...` 或 `goimports -w .`
- 测试过程中产生的脚本和 build 中间文件，如无必要则删除
- 未经用户同意，不得推送到远程

### 3. Review 流程
1. 本地 review（自查代码）
2. 创建 PR，等待远程 review
3. Review 通过后合并

### 4. 代码风格
- 不要过度设计，保持代码简洁和易读
- 使用中文注释，简洁明了，专业名词可用英文
- 遵循 Go 官方代码规范

---

## 二、新功能开发规范

### 1. 设计先行
- 开发前必须先设计方案
- 说明：改哪几个文件、每个文件做什么、是否影响已有逻辑
- 等待用户确认后再动手

### 2. 最小改动原则
- 只做当前目标要求的事情
- 不允许顺手优化、重构、整理结构
- 不允许修改未被点名的文件

### 3. 禁止行为
- 禁止大规模重构
- 禁止修改已有函数签名（除非明确要求）
- 禁止修改公共基础模块（除非明确要求）

---

## 三、当前开发目标

### 新增功能
1. **桌面端前端** - 基于 Tauri + React 的桌面应用，最终能够同时支持windows和macos
2. **多账号管理** - 支持多个小红书账号切换和隔离
3. **代理支持** - 支持 HTTP/HTTPS/SOCKS5 代理，指纹隔离
4. **定时发布** - 参考现有的发布图文/视频的函数，只是将最后点击的立即发布按钮变成点击定时发布，并选择时间即可

### 分支规划（按依赖顺序）
| 分支 | 功能 | 依赖 |
|------|------|------|
| `feat/database` | SQLite 基础设施 | - |
| `feat/multi-account` | 多账号管理 | database |
| `feat/proxy` | 代理/指纹隔离 | multi-account |
| `feat/scheduler` | 定时任务 | database |
| `feat/desktop` | 桌面前端 | multi-account, scheduler |

---

## 四、技术架构

### 技术栈
| 模块 | 技术 |
|------|------|
| 后端 | Go 1.24 + Gin |
| 浏览器自动化 | go-rod |
| 数据库 | SQLite (go-sqlite3) |
| 定时任务 | robfig/cron/v3 |
| 桌面前端 | React + Vite + Tauri 2.x |
| UI 组件 | shadcn/ui |
| 状态管理 | Zustand |

### 目录结构
```
XHSMCP/
├── main.go                     # 入口
├── app_server.go
├── service.go
├── routes.go
├── handlers_api.go             # HTTP API 处理器
├── mcp_server.go               # MCP 服务器
├── mcp_handlers.go             # MCP 工具处理器
├── middleware.go
├── types.go                    # 核心类型定义
│
├── desktop/                    # 桌面前端
│   ├── src/
│   │   ├── components/         # 公共组件
│   │   ├── pages/              # 页面组件
│   │   ├── services/           # API 调用
│   │   ├── store/              # 状态管理
│   │   ├── types/              # 类型定义
│   │   └── main.tsx            # 入口
│   ├── src-tauri/              # Tauri 后端 (Rust)
│   └── package.json
│
├── internal/                   # 内部模块
│   ├── account/                # 账号管理
│   │   ├── account.go          # 账号模型
│   │   ├── manager.go          # 账号管理器
│   │   └── repository.go       # 数据访问
│   ├── proxy/                  # 代理管理
│   │   ├── proxy.go            # 代理模型
│   │   ├── pool.go             # 代理池
│   │   └── fingerprint.go      # 指纹生成
│   ├── scheduler/              # 定时任务
│   │   ├── scheduler.go        # 调度器
│   │   ├── task.go             # 任务模型
│   │   └── repository.go       # 数据访问
│   └── db/                     # 数据库
│       ├── db.go               # SQLite 初始化
│       └── migrations.go       # 数据库迁移
│
├── browser/                    # 浏览器池（改造后）
│   ├── pool.go                 # 浏览器实例池
│   └── instance.go             # 单个实例封装
│
├── cookies/                    # Cookies 管理（改造后）
│   ├── manager.go              # 多账号支持
│   └── storage.go
│
├── xiaohongshu/                # 小红书核心业务（保持不变）
│   ├── login.go
│   ├── publish.go
│   ├── publish_video.go
│   ├── search.go
│   ├── feeds.go
│   ├── feed_detail.go
│   ├── comment_feed.go
│   ├── like_favorite.go
│   ├── user_profile.go
│   ├── navigate.go
│   └── types.go
│
├── configs/                    # 配置
├── errors/                     # 错误定义
├── pkg/                        # 工具包
└── data/
    └── xhs.db                  # SQLite 数据库文件
```

---

## 五、数据模型

### 1. 账号 (Account)
```go
type Account struct {
    ID         string    `json:"id" sqlite:"id PRIMARY KEY"`
    Name       string    `json:"name" sqlite:"name"`
    CookiePath string    `json:"cookie_path" sqlite:"cookie_path"`
    ProxyID    *string   `json:"proxy_id,omitempty" sqlite:"proxy_id"`
    Status     string    `json:"status" sqlite:"status"` // active/banned/expired
    CreatedAt  time.Time `json:"created_at" sqlite:"created_at"`
    UpdatedAt  time.Time `json:"updated_at" sqlite:"updated_at"`
}
```

### 2. 代理 (Proxy)
```go
type Proxy struct {
    ID       string `json:"id" sqlite:"id PRIMARY KEY"`
    Name     string `json:"name" sqlite:"name"`
    Type     string `json:"type" sqlite:"type"` // http/https/socks5
    Host     string `json:"host" sqlite:"host"`
    Port     int    `json:"port" sqlite:"port"`
    Username string `json:"username,omitempty" sqlite:"username"`
    Password string `json:"password,omitempty" sqlite:"password"`
}
```

### 3. 定时任务 (ScheduledTask)
```go
type ScheduledTask struct {
    ID          string    `json:"id" sqlite:"id PRIMARY KEY"`
    AccountID   string    `json:"account_id" sqlite:"account_id"`
    Type        string    `json:"type" sqlite:"type"` // post_image/post_video
    Payload     string    `json:"payload" sqlite:"payload"` // JSON
    ScheduledAt time.Time `json:"scheduled_at" sqlite:"scheduled_at"`
    Status      string    `json:"status" sqlite:"status"` // pending/running/completed/failed
    RetryCount  int       `json:"retry_count" sqlite:"retry_count"`
    CreatedAt   time.Time `json:"created_at" sqlite:"created_at"`
}
```

### 4. 浏览器指纹 (BrowserFingerprint)
```go
type BrowserFingerprint struct {
    UserAgent string
    Viewport  *Viewport
    Language  string
    TimeZone  string
    WebDriver bool   // 是否暴露 WebDriver
    Platform  string
}
```

---

## 六、API 端点设计

### 账号管理
| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /api/v1/accounts | 创建账号 |
| GET | /api/v1/accounts | 账号列表 |
| GET | /api/v1/accounts/:id | 账号详情 |
| DELETE | /api/v1/accounts/:id | 删除账号 |
| POST | /api/v1/accounts/:id/login | 获取登录二维码 |
| PUT | /api/v1/accounts/:id/proxy | 绑定代理 |

### 代理管理
| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /api/v1/proxies | 创建代理 |
| GET | /api/v1/proxies | 代理列表 |
| DELETE | /api/v1/proxies/:id | 删除代理 |

### 定时任务
| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /api/v1/tasks/scheduled | 创建定时任务 |
| GET | /api/v1/tasks/scheduled | 任务列表 |
| DELETE | /api/v1/tasks/scheduled/:id | 取消任务 |

---

## 七、数据库表结构

```sql
-- 账号表
CREATE TABLE accounts (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    cookie_path TEXT NOT NULL,
    proxy_id TEXT,
    status TEXT DEFAULT 'active',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (proxy_id) REFERENCES proxies(id)
);

-- 代理表
CREATE TABLE proxies (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    type TEXT NOT NULL,
    host TEXT NOT NULL,
    port INTEGER NOT NULL,
    username TEXT,
    password TEXT
);

-- 定时任务表
CREATE TABLE scheduled_tasks (
    id TEXT PRIMARY KEY,
    account_id TEXT NOT NULL,
    type TEXT NOT NULL,
    payload TEXT NOT NULL,
    scheduled_at DATETIME NOT NULL,
    status TEXT DEFAULT 'pending',
    retry_count INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (account_id) REFERENCES accounts(id)
);
```

---

## 八、桌面端页面结构

```
/
├── 账号管理 (Accounts)
│   ├── 账号列表
│   ├── 添加账号 (二维码登录)
│   └── 账号设置 (代理配置)
├── 内容发布 (Publish)
│   ├── 图文发布
│   ├── 视频发布
│   └── 定时任务管理
├── 内容中心 (Content)
│   ├── 已发布
│   ├── 草稿箱
│   └── 定时中
└── 设置
```

---

## 九、新增依赖

```go
// go.mod 新增
require (
    github.com/mattn/go-sqlite3 v1.14.22        // SQLite
    github.com/robfig/cron/v3 v3.0.1            // 定时任务
)
```

```json
// desktop/package.json
{
  "name": "xhs-desktop",
  "dependencies": {
    "react": "^18.3.1",
    "react-dom": "^18.3.1",
    "zustand": "^5.0.2",
    "axios": "^1.7.9",
    "@tauri-apps/api": "^2.2.0",
    "@tauri-apps/plugin-shell": "^2.0.1"
  },
  "devDependencies": {
    "@tauri-apps/cli": "^2.0.4",
    "@vitejs/plugin-react": "^4.3.4",
    "vite": "^6.0.3"
  }
}
```

---

## 十、任务完成后输出

完成开发任务后，必须输出：
1. 本次修改解决了什么
2. 修改了哪些文件
3. 是否可能影响旧功能
4. 哪些地方需要重点测试
