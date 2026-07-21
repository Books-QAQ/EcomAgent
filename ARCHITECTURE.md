# 电商平台 + AI Agent 购物助手 — 架构框架与实施计划书

> **设计师**：高级 AI 全栈开发工程师  
> **日期**：2026-07-21  
> **目标**：Go 全栈电商平台，内置 AI Agent 智能购物助手，实现从商品浏览到下单一体的智能购物体验

---

## 一、整体架构

```
┌──────────────────────────────────────────────────────────────┐
│                       Frontend (Next.js)                     │
│   ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌────────────┐ │
│   │ 商品浏览  │  │ 购物车   │  │ 订单中心  │  │ AI 对话窗  │ │
│   └──────────┘  └──────────┘  └──────────┘  └────────────┘ │
└────────────────────────┬─────────────────────────────────────┘
                         │ HTTP/WebSocket/gRPC
┌────────────────────────┴─────────────────────────────────────┐
│                    API Gateway (Kong/Go)                      │
│   ┌──────────────────────────────────────────────────────┐   │
│   │              Go Gin 微服务集群                         │   │
│   │                                                       │   │
│   │  ┌──────────┐ ┌──────────┐ ┌──────────────────────┐  │   │
│   │  │ 用户服务  │ │ 商品服务  │ │    AI Agent 服务     │  │   │
│   │  │ auth     │ │ product  │ │  ┌────────────────┐  │  │   │
│   │  └──────────┘ └──────────┘ │  │ Intent Parser  │  │  │   │
│   │  ┌──────────┐ ┌──────────┐ │  │ Product Search │  │  │   │
│   │  │ 订单服务  │ │ 支付服务  │ │  │ Recommend      │  │  │   │
│   │  │ order    │ │ payment  │ │  │ Cart Manager   │  │  │   │
│   │  └──────────┘ └──────────┘ │  │ Order Assistant│  │  │   │
│   │  ┌──────────┐ ┌──────────┐ │  └────────────────┘  │  │   │
│   │  │ 库存服务  │ │ 搜索服务  │ │                       │  │   │
│   │  │ inventory│ │ search   │ │  LLM: 意图→工具链→回复 │  │   │
│   │  └──────────┘ └──────────┘ └──────────────────────┘  │   │
│   └──────────────────────────────────────────────────────┘   │
└────────────────────────┬─────────────────────────────────────┘
                         │
┌────────────────────────┴─────────────────────────────────────┐
│                      Data Layer                              │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────┐   │
│  │ MySQL    │ │ Redis    │ │ ES       │ │ Milvus/Qdrant│   │
│  │ (主存储)  │ │ (缓存)   │ │ (搜索)   │ │ (向量/语义)  │   │
│  └──────────┘ └──────────┘ └──────────┘ └──────────────┘   │
│  ┌──────────┐ ┌──────────┐                                  │
│  │ RocketMQ │ │ MinIO    │                                  │
│  │ (消息)   │ │ (图片)   │                                  │
│  └──────────┘ └──────────┘                                  │
└─────────────────────────────────────────────────────────────┘
```

### 架构决策

| 决策点 | 选择 | 理由 |
|--------|------|------|
| 架构风格 | 模块化微服务 | 电商业务域边界清晰，独立部署/扩缩容 |
| 服务通信 | gRPC (内部) + HTTP (对外) | 高性能内部调用 + 前端友好 REST API |
| AI Agent 定位 | 独立服务 + MCP 协议 | Agent 作为一等公民，通过工具链解耦业务 |
| 前端 | Next.js (SSR) | SEO 友好 + 优异的 DX |
| 消息 | RocketMQ | 订单状态机、库存同步等异步场景 |

---

## 二、技术栈

```
后端 (Go)
├── Web 框架      Gin + net/http
├── ORM           GORM V2
├── RPC           gRPC + protobuf
├── 消息队列       RocketMQ (或 Redis Stream 降级)
├── 配置管理       Viper
├── 日志           Zap
├── 链路追踪       OpenTelemetry
├── 服务治理       Go-Zero / Kratos 脚手架
└── AI Agent      LangChainGo + 自研 ToolChain

数据层
├── 主存储         MySQL 8.0 (InnoDB)
├── 缓存           Redis 7 (Cluster)
├── 搜索引擎       Elasticsearch 8
├── 向量数据库     Milvus / Qdrant
└── 对象存储       MinIO (兼容 S3)

前端
├── 框架          Next.js 14 (App Router)
├── UI            shadcn/ui + Tailwind CSS
├── 状态管理       Zustand
├── AI 对话        @ai-sdk/react + Server Actions
└── 实时          WebSocket (Centrifugo / Go gorilla/websocket)

DevOps
├── 容器          Docker + K8s
├── CI/CD         GitHub Actions
├── 监控           Prometheus + Grafana
└── 日志           ELK / Loki
```

---

## 三、项目结构（Monorepo）

```
ecommerce-ai-agent/
├── apps/
│   ├── web/                    # Next.js 前端
│   │   ├── app/
│   │   │   ├── products/       # 商品浏览/搜索
│   │   │   ├── cart/           # 购物车
│   │   │   ├── orders/         # 订单
│   │   │   ├── chat/           # AI 对话界面
│   │   │   └── user/           # 用户中心
│   │   └── components/
│   │       ├── ui/             # shadcn 组件
│   │       ├── chat/           # AI 对话组件
│   │       └── product/        # 商品卡片等
│   │
│   └── admin/                  # 管理后台 (可选)
│
├── services/                   # Go 微服务
│   ├── gateway/                # API 网关
│   │   ├── cmd/main.go
│   │   ├── internal/
│   │   │   ├── middleware/     # 鉴权/限流/日志
│   │   │   ├── proxy/          # 反向代理路由
│   │   │   └── handler/        # 聚合接口
│   │   └── config/
│   │
│   ├── user/                   # 用户服务
│   │   ├── cmd/main.go
│   │   ├── internal/
│   │   │   ├── model/user.go
│   │   │   ├── dao/user_dao.go
│   │   │   ├── service/user_svc.go
│   │   │   └── handler/user_handler.go
│   │   ├── proto/user.proto
│   │   └── config/
│   │
│   ├── product/                # 商品服务
│   │   ├── cmd/main.go
│   │   ├── internal/
│   │   │   ├── model/          # Product, SKU, Category, Brand
│   │   │   ├── dao/
│   │   │   ├── service/
│   │   │   └── handler/
│   │   ├── proto/product.proto
│   │   └── config/
│   │
│   ├── order/                  # 订单服务
│   │   ├── cmd/main.go
│   │   ├── internal/
│   │   │   ├── model/          # Order, OrderItem, OrderStateMachine
│   │   │   ├── dao/
│   │   │   ├── service/        # 含 Saga 事务编排
│   │   │   └── handler/
│   │   ├── proto/order.proto
│   │   └── config/
│   │
│   ├── cart/                   # 购物车服务
│   │   ├── cmd/main.go
│   │   ├── internal/           # Redis 为主, MySQL 持久化
│   │   └── proto/cart.proto
│   │
│   ├── payment/                # 支付服务
│   │   ├── cmd/main.go
│   │   ├── internal/           # 支付宝/微信/Stripe 适配器
│   │   └── proto/payment.proto
│   │
│   ├── inventory/              # 库存服务
│   │   ├── cmd/main.go
│   │   ├── internal/           # 预占/释放/扣减，Redis Lua 原子操作
│   │   └── proto/inventory.proto
│   │
│   ├── search/                 # 搜索服务
│   │   ├── cmd/main.go
│   │   ├── internal/           # ES 同步 + 搜索 DSL
│   │   └── proto/search.proto
│   │
│   └── ai-agent/               # ★ AI Agent 核心服务
│       ├── cmd/main.go
│       ├── internal/
│       │   ├── agent/           # Agent 核心引擎
│       │   │   ├── engine.go          # ReAct / Plan-Execute 循环
│       │   │   ├── memory.go          # 对话上下文 + 用户偏好
│       │   │   └── planner.go         # 意图分解与规划
│       │   ├── intent/          # 意图识别
│       │   │   ├── classifier.go      # 意图分类器
│       │   │   ├── slot_filler.go     # 槽位填充
│       │   │   └── prompts.go         # Prompt 模板
│       │   ├── tools/           # Agent 工具集
│       │   │   ├── search_products.go  # 商品搜索工具
│       │   │   ├── recommend.go       # 推荐工具
│       │   │   ├── compare.go         # 对比工具
│       │   │   ├── cart_ops.go        # 购物车操作
│       │   │   ├── order_query.go     # 订单查询
│       │   │   ├── price_check.go     # 价格查询
│       │   │   └── after_sales.go     # 售后工具
│       │   ├── recommendation/ # 推荐引擎
│       │   │   ├── collaborative.go   # 协同过滤
│       │   │   ├── content_based.go   # 内容推荐
│       │   │   └── llm_ranker.go      # LLM 重排序
│       │   ├── vector/         # 向量语义
│       │   │   ├── embedding.go       # 商品/Query 向量化
│       │   │   └── store.go           # Milvus 向量存储
│       │   ├── handler/        # HTTP/WS Handler
│       │   │   ├── chat_http.go       # REST 对话
│       │   │   └── chat_ws.go         # WebSocket 实时流
│       │   └── mcp/            # MCP 服务端（对外暴露工具）
│       │       └── server.go
│       └── proto/ai-agent.proto
│
├── pkg/                        # 共享包
│   ├── errcode/                # 统一错误码
│   ├── response/               # 统一响应格式
│   ├── middleware/              # 通用中间件
│   ├── jwt/                    # JWT 工具
│   ├── mq/                     # 消息队列客户端
│   └── tracing/                # 链路追踪
│
├── deploy/                     # 部署配置
│   ├── docker-compose.yml      # 本地开发
│   ├── k8s/                    # K8s manifests
│   └── terraform/              # IaC (可选)
│
├── docs/
│   ├── ARCHITECTURE.md         # 本文档
│   ├── API.md                  # 接口文档
│   └── AI_AGENT_DESIGN.md      # AI Agent 详细设计
│
├── Makefile
├── go.work                     # Go workspace
└── README.md
```

---

## 四、AI Agent 购物助手核心设计

### 4.1 Agent 架构

```
用户输入: "我想买一台适合编程的笔记本电脑，预算8000左右"
                              │
                              ▼
                    ┌─────────────────┐
                    │   Intent Layer  │
                    │  意图识别+槽位填充 │
                    └────────┬────────┘
                             │ intent: product_search
                             │ slots: {category:laptop, budget:8000, use_case:coding}
                             ▼
                    ┌─────────────────┐
                    │   Planner       │
                    │  规划执行步骤     │
                    └────────┬────────┘
                             │ plan: [search, filter_by_price, recommend, compare]
                             ▼
              ┌──────────────────────────────┐
              │      Tool Executor (ReAct)    │
              │                               │
              │  ┌─────────────────────────┐  │
              │  │ Tool 1: search_products │──▶ ES + Milvus 混合搜索
              │  │ → 返回 15 款候选商品     │  │
              │  └─────────────────────────┘  │
              │  ┌─────────────────────────┐  │
              │  │ Tool 2: filter_by_price │──▶ 价格过滤
              │  │ → 筛选至 6 款            │  │
              │  └─────────────────────────┘  │
              │  ┌─────────────────────────┐  │
              │  │ Tool 3: recommend       │──▶ LLM 重排序
              │  │ → 精选 Top 3 + 理由      │  │
              │  └─────────────────────────┘  │
              └──────────────┬───────────────┘
                             │
                             ▼
                    ┌─────────────────┐
                    │   Response Gen  │
                    │  自然语言生成回复  │
                    └────────┬────────┘
                             │
                             ▼
               "为您找到 3 款适合编程的笔记本：
                1. ThinkPad X1 Carbon — ¥7999 | i7/16G/512G | 程序员经典之选
                2. MacBook Air M3 — ¥8499 | M3/16G/256G | Unix 原生，开发体验极佳
                3. 华硕灵耀14 — ¥7299 | Ultra7/32G/1T | 性价比之王
                
                需要我帮您详细对比或加入购物车吗？"
```

### 4.2 Agent 引擎核心——ReAct 循环

```go
// ai-agent/internal/agent/engine.go

type AgentEngine struct {
    llm      llm.Client        // LLM 客户端 (GPT-4 / DeepSeek / Qwen)
    tools    map[string]Tool   // 注册的工具集
    memory   *ConversationMemory
    maxSteps int               // 最大推理步数，防止死循环
}

func (e *AgentEngine) Run(ctx context.Context, userMsg string) (*AgentResponse, error) {
    // 1. 加载上下文
    history := e.memory.Load(ctx)
    
    step := 0
    for step < e.maxSteps {
        step++
        
        // 2. LLM 推理：下一步是调用工具还是结束？
        action := e.llm.Decide(ctx, userMsg, history, e.toolSchemas())
        
        switch action.Type {
        case "tool_call":
            // 3. 执行工具
            result := e.executeTool(ctx, action.ToolName, action.Args)
            // 4. 将工具结果加入上下文
            history = append(history, Turn{Role: "tool", Content: result})
            
        case "final_answer":
            // 5. 生成最终回复
            return &AgentResponse{
                Content:     action.Content,
                Products:    action.Products,    // 附带商品卡片
                Suggestions: action.Suggestions, // 后续建议
            }, nil
        }
    }
    return nil, ErrMaxStepsExceeded
}
```

### 4.3 Agent 工具集设计

| 工具名称 | 功能 | 输入 | 输出 |
|---------|------|------|------|
| `search_products` | 语义搜索商品 | query, filters | Product[] |
| `get_product_detail` | 获取商品详情 | product_id | ProductDetail |
| `compare_products` | 多商品对比 | product_ids[] | ComparisonTable |
| `recommend` | 智能推荐 | user_prefs, context | Product[] + 推荐理由 |
| `check_price` | 实时价格查询 | product_id | PriceInfo |
| `check_inventory` | 库存查询 | product_id, sku_id | StockInfo |
| `add_to_cart` | 加入购物车 | product_id, sku_id, qty | CartStatus |
| `remove_from_cart` | 移除购物车 | cart_item_id | CartStatus |
| `view_cart` | 查看购物车 | — | CartItems[] |
| `create_order` | 创建订单 | cart_item_ids[], address_id | OrderPreview |
| `query_order` | 查询订单 | order_id | OrderDetail |
| `track_order` | 物流追踪 | order_id | TrackingInfo |
| `apply_coupon` | 使用优惠券 | coupon_code, cart | Discount |
| `after_sales` | 售后咨询 | order_id, issue | Resolution |

### 4.4 多轮对话记忆系统

```go
// 三级记忆模型
type MemorySystem struct {
    ShortTerm  *CircularBuffer    // 最近 N 轮对话 (Redis List)
    LongTerm   *VectorStore       // 历史重要对话摘要 (Milvus)
    UserProfile *UserPreferences  // 用户长期偏好 (MySQL)
}

type UserPreferences struct {
    ID            int64
    UserID        int64
    PriceRange    [2]float64      // 价格偏好区间
    FavCategories []string         // 偏好品类
    FavBrands     []string         // 偏好品牌
    PurchaseCycle map[string]int   // 品类购买周期 (天)
    StyleTags     []string         // 风格标签
    UpdatedAt     time.Time
}
```

---

## 五、核心数据模型（MySQL）

```sql
-- 用户
CREATE TABLE `user` (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    nickname VARCHAR(64),
    avatar_url VARCHAR(256),
    phone VARCHAR(16) UNIQUE,
    status TINYINT DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- 商品分类
CREATE TABLE `category` (
    id INT PRIMARY KEY AUTO_INCREMENT,
    parent_id INT DEFAULT 0,
    name VARCHAR(64),
    level TINYINT,
    path VARCHAR(128),        -- 分类路径 "1/12/156"
    icon_url VARCHAR(256)
);

-- 商品 SPU
CREATE TABLE `product` (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    title VARCHAR(256) NOT NULL,
    sub_title VARCHAR(512),
    category_id INT,
    brand_id INT,
    main_image VARCHAR(512),
    images JSON,              -- ["url1","url2"]
    description TEXT,          -- 富文本详情
    tags JSON,                 -- ["新品","热卖","限时"]
    status TINYINT DEFAULT 1,  -- 1上架 0下架
    sales INT DEFAULT 0,       -- 累计销量
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_category (category_id),
    INDEX idx_status (status),
    FULLTEXT idx_title (title)
);

-- 商品 SKU
CREATE TABLE `sku` (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    product_id BIGINT NOT NULL,
    sku_code VARCHAR(64) UNIQUE,
    spec JSON,                 -- {"颜色":"银色","存储":"512G"}
    price DECIMAL(10,2) NOT NULL,
    origin_price DECIMAL(10,2),
    stock INT DEFAULT 0,       -- Redis 为主，MySQL 为持久化
    image VARCHAR(512),
    status TINYINT DEFAULT 1,
    INDEX idx_product (product_id)
);

-- 订单
CREATE TABLE `order` (
    id BIGINT PRIMARY KEY,
    order_no VARCHAR(32) UNIQUE NOT NULL,
    user_id BIGINT NOT NULL,
    status TINYINT NOT NULL,   -- 状态机: 待支付→已支付→发货中→已收货→完成
    total_amount DECIMAL(10,2),
    discount_amount DECIMAL(10,2) DEFAULT 0,
    pay_amount DECIMAL(10,2),
    pay_type TINYINT,          -- 1支付宝 2微信
    pay_time DATETIME,
    delivery_name VARCHAR(64),
    delivery_phone VARCHAR(16),
    delivery_address VARCHAR(256),
    source TINYINT DEFAULT 1,  -- 1普通 2AI助手推荐 3直播
    ai_session_id VARCHAR(64), -- AI 对话会话ID（溯源）
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_user (user_id),
    INDEX idx_status (status)
);

-- AI 对话会话
CREATE TABLE `ai_session` (
    id VARCHAR(64) PRIMARY KEY,
    user_id BIGINT NOT NULL,
    title VARCHAR(256),          -- AI 自动生成摘要标题
    messages JSON,               -- 完整对话历史 (或存对象存储)
    intent_tags JSON,            -- ["product_search","compare","order"]
    result_type TINYINT,         -- 0无转化 1加购 2下单 3支付
    result_order_id BIGINT,      -- 转化订单ID
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_user (user_id)
);

-- 用户画像 (AI)
CREATE TABLE `user_profile` (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_id BIGINT UNIQUE,
    preferences JSON,            -- 偏好向量
    embedding JSON,              -- 用户 Embedding (1536维)
    tags JSON,                   -- ["程序员","游戏玩家","摄影爱好者"]
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

---

## 六、订单状态机 (Saga 模式)

```
                    ┌──────────┐
                    │ 待支付    │──超时──▶ 已取消
                    └────┬─────┘
                    pay  │
                    ┌────▼─────┐
                    │ 已支付    │
                    └────┬─────┘
                    ship │
                    ┌────▼─────┐
                    │ 配送中    │
                    └────┬─────┘
                  receive│
                    ┌────▼─────┐
                    │ 已签收    │
                    └────┬─────┘
                    done │     │ refund
                    ┌────▼──┐ ┌▼──────────┐
                    │ 已完成 │ │ 退款处理中  │
                    └───────┘ └────────────┘
```

**分布式事务策略**：创建订单 = 预占库存 → 创建订单记录 → 扣减库存。任意失败则补偿回滚。通过 RocketMQ 事务消息保证最终一致性。

---

## 七、AI Agent 购物助手的 4 个核心场景

### 场景 1：需求探索型
> 用户："我想给女朋友买个生日礼物，她喜欢运动和摄影"

Agent 策略：意图识别 → 多维度搜索（运动+摄影+女性+礼物场景）→ LLM 交叉推荐 → 附送礼建议

### 场景 2：明确目标型
> 用户："iPhone 16 Pro 256G 深色，现在最低价是多少？"

Agent 策略：精确匹配 → 实时比价 → 库存确认 → 一键加购引导

### 场景 3：对比决策型
> 用户："帮我对比一下索尼A7M4和佳能R6 Mark II"

Agent 策略：双商品拉取 → 多维度解析（参数/价格/口碑/适用场景）→ 结构化对比表 → 个人化建议

### 场景 4：下单辅助型
> 用户："把我购物车里的东西下单，用默认地址，有优惠券帮我用上"

Agent 策略：购物车确认 → 优惠券匹配 → 地址确认 → 创建订单预览 → 用户确认 → 支付引导

---

## 八、LLM 选型策略

| 场景 | 模型 | 理由 |
|------|------|------|
| 意图识别 | DeepSeek-V3 / Qwen-2.5-7B | 快速分类，低延迟，本地部署可行 |
| 复杂推理/推荐 | DeepSeek-R1 / GPT-4o | 深度推理，多步规划 |
| 商品描述生成 | Qwen-Plus | 中文理解强，性价比高 |
| Embedding | BGE-M3 / text-embedding-3 | 多语言语义向量 |
| 实时对话 | DeepSeek-V3 | 速度+质量平衡 |
| 本地降级 | Qwen-2.5-14B-GGUF (llama.cpp) | 网络不可用时的本地兜底 |

---

## 九、实施路线图

### Phase 1：基础骨架（2周）

| 任务 | 产出 |
|------|------|
| Monorepo 初始化 + Go workspace | `go.work`, Makefile, 目录结构 |
| 用户服务 (注册/登录/JWT) | `services/user` 完整 CRUD + 鉴权 |
| 商品服务 (SPU/SKU/分类/品牌) | `services/product` 基础 CRUD |
| API Gateway 基础路由 | `services/gateway` 反向代理 |
| Docker Compose 本地开发环境 | MySQL + Redis + ES 一键启动 |
| 前端骨架 (Next.js + shadcn) | 商品列表页 + 基础布局 |

### Phase 2：电商核心（3周）

| 任务 | 产出 |
|------|------|
| 购物车服务 (Redis) | 添加/删除/修改/合并 |
| 订单服务 + Saga 状态机 | 创建/支付/发货/签收 |
| 库存服务 (预占-扣减-释放) | Redis Lua 原子操作 |
| 支付对接 (支付宝沙箱) | 扫码支付 + 回调 |
| 搜索服务 (ES 同步+搜索) | 全文搜索 + 筛选聚合 |
| 前端页面：购物车/订单/支付 | 完整购买链路 |

### Phase 3：AI Agent 核心（3周）

| 任务 | 产出 |
|------|------|
| Agent 引擎 (ReAct 循环) | `ai-agent/internal/agent/engine.go` |
| 意图识别模块 | LLM 分类 + 槽位填充 |
| 工具集（搜索/推荐/对比/购物车） | 6+ Tool 实现 |
| 向量化 + Milvus | 商品 Embedding + 语义检索 |
| 多轮对话记忆系统 | Short-term + Long-term + 用户画像 |
| 对话流式输出 (SSE/WebSocket) | 打字机效果 |
| 前端 AI 对话组件 | 气泡式聊天 + 商品卡片嵌入 |

### Phase 4：智能增强（2周）

| 任务 | 产出 |
|------|------|
| 智能推荐 (协同过滤 + LLM重排) | 个性化推荐流 |
| 用户画像自动更新 | 行为埋点 → 画像迭代 |
| 优惠券智能匹配 | Agent 下单时自动用券 |
| 售后 AI 客服 | 退换货引导 + 常见问题 |
| 管理后台 (商品/订单管理) | `apps/admin` |

### Phase 5：生产就绪（2周）

| 任务 | 产出 |
|------|------|
| K8s 部署配置 | 全套 `deploy/k8s/` yaml |
| Prometheus + Grafana 监控 | 仪表盘 + 告警规则 |
| 压力测试 (wrk/k6) | QPS 报告 |
| CI/CD Pipeline | GitHub Actions 自动构建部署 |
| 文档完善 | API 文档 + 运维手册 |

**总工期预估：12 周（3 个月），2-3 人团队**

---

## 十、关键非功能性指标

| 指标 | 目标 | 验证方式 |
|------|------|----------|
| 商品搜索响应 | P99 < 200ms | ES + Redis 缓存 |
| AI 对话首字延迟 | P99 < 1.5s | 流式输出 + 预热 |
| 下单 QPS | > 1000 | 库存 Redis + 异步落库 |
| 系统可用性 | 99.9% | K8s 多副本 + 熔断降级 |
| AI 推荐转化率 | > 8% | A/B 实验对比 |

---

## 十一、风险与降级

| 风险 | 降级方案 |
|------|---------|
| LLM 服务不可用 | 本地 Qwen-2.5-GGUF 兜底 → 关键词搜索降级 |
| Redis 故障 | 库存切 MySQL 直接操作（牺牲性能保可用） |
| Milvus 不可用 | ES kNN 搜索降级 |
| 高并发下单 | 排队 + 异步削峰 (RocketMQ) |
| AI 幻觉（编造商品） | 所有工具返回必须携带 `source: "real_db"` 标记，前端校验 |

---

> 📌 **下一步**：确认框架方向后，可按 Phase 1 开始编码实施。
> 每个 Phase 内部采用 TDD 模式，先写测试再写实现，逐步交付。
