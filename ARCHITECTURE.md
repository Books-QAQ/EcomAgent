# E-Commerce AI Agent — 商家端物流管理全栈架构设计

> **版本**: v1.0  
> **作者**: 资深 AI 应用工程师  
> **日期**: 2026-07-21  
> **定位**: 面向商家端的物流管理全栈项目 + 内置业务 Agent 完整落地场景

---

## 目录

1. [项目概述](#1-项目概述)
2. [系统架构](#2-系统架构)
3. [微服务设计](#3-微服务设计)
4. [AI Agent 引擎](#4-ai-agent-引擎)
5. [核心数据模型](#5-核心数据模型)
6. [API 设计](#6-api-设计)
7. [前端设计](#7-前端设计)
8. [技术选型](#8-技术选型)
9. [实施路线](#9-实施路线)
10. [部署与运维](#10-部署与运维)

---

## 1. 项目概述

### 1.1 业务背景

中小型电商商家在物流管理上面临核心痛点：

| 痛点 | 现状 | AI Agent 解决方案 |
|------|------|------------------|
| **物流查询低效** | 逐个平台/快递官网查 | 一句话查询："最近3天发货情况" |
| **异常处理滞后** | 人工刷页面发现异常 | Agent 主动监控 + 智能告警 + 处理建议 |
| **发货决策繁琐** | 手动比价选物流商 | Agent 自动推荐最优方案 |
| **退货管理混乱** | Excel 记录、微信沟通 | Agent 全流程自动化跟踪 |
| **数据分析缺失** | 不知道哪家快递慢、贵 | Agent 多维分析 + 可视化报表 |

### 1.2 项目目标

构建一个 **以 AI Agent 为核心交互入口** 的商家端物流管理平台：
- 商家通过 **自然语言对话** 完成物流管理操作
- Agent 理解意图 → 调用工具 → 执行操作 → 返回结果
- 同时保留传统 Web UI 作为辅助管理界面
- 从物流场景切入，架构可扩展至库存、采购、客服等全业务线

### 1.3 核心功能矩阵

```
                    ┌─────────────────────────────────────┐
                    │         AI Agent 对话入口             │
                    │  "帮我查一下最近3天有哪些异常订单"      │
                    └──────────────┬──────────────────────┘
                                   │
    ┌──────────┬──────────┬────────┼────────┬──────────┬──────────┐
    │ 发货管理  │ 物流追踪  │ 仓储管理 │ 异常处理  │ 退货管理  │ 数据分析  │
    │          │          │         │         │          │          │
    │· 批量发货 │· 轨迹查询 │· 库存预警│· 延迟告警│· 退货审批 │· 时效分析 │
    │· 物流比价 │· 多平台聚合│· 出入库  │· 丢件处理│· 退款关联 │· 成本分析 │
    │· 电子面单 │· 签收确认 │· 盘点   │· 智能建议│· 质检管理 │· 物流商评分│
    └──────────┴──────────┴─────────┴──────────┴──────────┴──────────┘
```

---

## 2. 系统架构

### 2.1 整体架构图

```
┌──────────────────────────────────────────────────────────────────┐
│                        Frontend Layer                             │
│  ┌──────────────────────┐    ┌──────────────────────────────┐    │
│  │   Next.js Web UI     │    │  AI Chat Panel (SSE Stream)  │    │
│  │  (shadcn/ui + React) │    │  (对话式物流管理)              │    │
│  └──────────┬───────────┘    └──────────────┬───────────────┘    │
└─────────────┼──────────────────────────────┼─────────────────────┘
              │                              │
┌─────────────┼──────────────────────────────┼─────────────────────┐
│             ▼              API Gateway (Gin)               ▼      │
│  ┌──────────────────────────────────────────────────────────┐    │
│  │   鉴权 (JWT)  │  限流  │  路由  │  SSE 代理  │  日志       │    │
│  └──────────────────────────────────────────────────────────┘    │
└─────────────┬────────────────────────────────────────────────────┘
              │
┌─────────────┼────────────────────────────────────────────────────┐
│             ▼              Service Layer (Go 微服务)               │
│  ┌──────────┬──────────┬──────────┬──────────┬──────────────┐   │
│  │  user    │  order   │logistics │ warehouse│  ai-agent    │   │
│  │ 用户/认证 │ 订单管理  │ 物流服务  │ 仓储管理  │  AI 引擎     │   │
│  │ JWT/OAuth│ 状态机   │ 轨迹/面单 │ 库存/盘点  │ ReAct/Tools  │   │
│  └──────────┴──────────┴──────────┴──────────┴──────────────┘   │
│                                                                    │
│  ┌──────────┬──────────┬──────────┬──────────┐                   │
│  │ shipment │  return  │notify    │ analytics│                   │
│  │ 发货管理  │ 退货售后  │ 消息通知  │ 数据分析  │                   │
│  │ 比价/匹配 │ 退款/质检 │ 飞书/邮件 │ 报表/看板 │                   │
│  └──────────┴──────────┴──────────┴──────────┘                   │
└─────────────┬────────────────────────────────────────────────────┘
              │
┌─────────────┼────────────────────────────────────────────────────┐
│             ▼              Data Layer                              │
│  ┌──────────┬──────────┬──────────┬──────────┬──────────┐       │
│  │  MySQL   │  Redis   │  Kafka   │  MinIO   │  Milvus  │       │
│  │ 业务数据  │ 缓存/会话 │ 消息队列  │ 文件存储  │ 向量检索  │       │
│  └──────────┴──────────┴──────────┴──────────┴──────────┘       │
└──────────────────────────────────────────────────────────────────┘
```

### 2.2 项目目录结构 (Monorepo)

```
ecommerce-ai-agent/
├── cmd/                            # 各服务入口
│   ├── gateway/main.go             # API 网关
│   ├── user/main.go                # 用户服务
│   ├── order/main.go               # 订单服务
│   ├── logistics/main.go           # 物流服务
│   ├── warehouse/main.go           # 仓储服务
│   ├── shipment/main.go            # 发货服务
│   ├── return/main.go              # 退货服务
│   ├── notify/main.go              # 通知服务
│   ├── analytics/main.go           # 分析服务
│   └── ai-agent/main.go            # AI Agent 引擎
│
├── internal/                       # 各服务私有代码
│   ├── gateway/
│   │   ├── handler/                # HTTP 处理器
│   │   ├── middleware/             # 中间件 (JWT/限流/日志)
│   │   └── router/                 # 路由注册
│   │
│   ├── user/
│   │   ├── model/                  # 用户模型
│   │   ├── dao/                    # 数据访问层
│   │   ├── service/                # 业务逻辑层
│   │   └── handler/                # HTTP/RPC 处理器
│   │
│   ├── order/
│   │   ├── model/                  # 订单数据模型
│   │   ├── dao/
│   │   ├── service/
│   │   ├── handler/
│   │   └── saga/                   # Saga 分布式事务编排
│   │
│   ├── logistics/
│   │   ├── model/                  # 物流模型
│   │   ├── dao/
│   │   ├── service/
│   │   ├── handler/
│   │   └── provider/               # 物流商适配器 (顺丰/中通/圆通...)
│   │
│   ├── warehouse/
│   │   ├── model/
│   │   ├── dao/
│   │   ├── service/
│   │   └── handler/
│   │
│   ├── shipment/
│   │   ├── model/
│   │   ├── dao/
│   │   ├── service/
│   │   ├── handler/
│   │   └── calculator/             # 运费/时效计算引擎
│   │
│   ├── return/
│   │   ├── model/
│   │   ├── dao/
│   │   ├── service/
│   │   └── handler/
│   │
│   ├── notify/
│   │   ├── model/
│   │   ├── sender/                 # 多渠道发送器 (飞书/邮件/短信)
│   │   └── template/               # 消息模板
│   │
│   ├── analytics/
│   │   ├── model/
│   │   ├── service/
│   │   └── handler/
│   │
│   └── ai-agent/
│       ├── engine/                 # Agent 引擎核心
│       │   ├── agent.go            # ReAct 循环
│       │   ├── planner.go          # 任务规划器
│       │   └── executor.go         # 工具执行器
│       ├── tool/                   # 业务工具集
│       │   ├── registry.go         # 工具注册中心
│       │   ├── logistics_tools.go  # 物流工具
│       │   ├── order_tools.go      # 订单工具
│       │   ├── shipment_tools.go   # 发货工具
│       │   ├── warehouse_tools.go  # 仓储工具
│       │   └── analytics_tools.go  # 分析工具
│       ├── llm/                    # LLM 客户端
│       │   ├── client.go           # 统一接口
│       │   ├── openai.go           # OpenAI 适配
│       │   └── deepseek.go         # DeepSeek 适配
│       ├── memory/                 # 记忆系统
│       │   ├── short_term.go       # 短期记忆 (Redis)
│       │   ├── long_term.go        # 长期记忆 (Milvus)
│       │   └── user_profile.go     # 用户画像 (MySQL)
│       ├── handler/                # SSE 流式对话接口
│       └── prompt/                 # Prompt 模板管理
│           ├── system.go           # 系统 Prompt
│           └── few_shot.go         # Few-shot 示例
│
├── pkg/                            # 共享工具包
│   ├── config/                     # 统一配置 (Viper)
│   ├── db/                         # 数据库连接池
│   │   ├── mysql.go
│   │   └── redis.go
│   ├── es/                         # Elasticsearch 客户端
│   ├── mq/                         # 消息队列 (Kafka)
│   ├── milvus/                     # 向量数据库客户端
│   ├── minio/                      # 对象存储客户端
│   ├── logger/                     # 日志 (Zap)
│   ├── errs/                       # 统一错误码
│   ├── auth/                       # JWT 鉴权工具
│   ├── pagination/                 # 分页工具
│   └── utils/                      # 通用工具函数
│
├── proto/                          # Protobuf 定义 (gRPC 服务间通信)
│   ├── user.proto
│   ├── order.proto
│   ├── logistics.proto
│   ├── warehouse.proto
│   └── common.proto
│
├── web/                            # Next.js 前端
│   ├── app/                        # App Router
│   ├── components/                 # UI 组件
│   ├── hooks/                      # 自定义 Hooks
│   ├── lib/                        # 工具函数
│   └── styles/                     # 样式
│
├── deploy/                         # 部署配置
│   ├── docker/
│   │   ├── Dockerfile
│   │   └── docker-compose.yml
│   └── k8s/                        # Kubernetes (Phase 5)
│
├── scripts/                        # 运维脚本
│   ├── migrate.sh                  # 数据库迁移
│   └── seed.sh                     # 测试数据填充
│
├── docs/                           # 文档
│   ├── api/                        # API 文档
│   └── adr/                        # 架构决策记录
│
├── ARCHITECTURE.md                 # 本文档
├── Makefile                        # 构建/运行命令
├── go.mod
└── go.sum
```

### 2.3 服务通信矩阵

| | gateway | user | order | logistics | warehouse | shipment | return | notify | analytics | ai-agent |
|---|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| **gateway** | - | HTTP | HTTP | HTTP | HTTP | HTTP | HTTP | HTTP | HTTP | SSE |
| **user** | - | - | gRPC | - | - | - | - | gRPC | - | gRPC |
| **order** | - | - | - | gRPC | - | gRPC | gRPC | Kafka | - | gRPC |
| **logistics** | - | - | - | - | - | gRPC | - | Kafka | - | gRPC |
| **warehouse** | - | - | - | - | - | - | - | Kafka | - | gRPC |
| **shipment** | - | - | - | - | - | - | - | - | - | gRPC |
| **return** | - | - | - | - | - | - | - | - | - | gRPC |
| **notify** | - | - | - | - | - | - | - | - | - | gRPC |
| **analytics** | - | - | - | - | - | - | - | - | - | gRPC |
| **ai-agent** | - | - | - | - | - | - | - | - | - | - |

> **约定**: 同步查询用 gRPC，异步事件用 Kafka，前端交互用 HTTP/SSE

---

## 3. 微服务设计

### 3.1 网关服务 (gateway)

**职责**: 统一入口，鉴权，路由转发，SSE 代理

| 中间件 | 功能 |
|--------|------|
| JWT Auth | Token 校验，用户身份注入 |
| Rate Limiter | 每用户/IP QPS 限制 |
| CORS | 跨域处理 |
| Request Logger | 请求日志记录 |
| SSE Proxy | AI Agent 流式响应代理 |

### 3.2 用户服务 (user)

**职责**: 商家注册/登录、店铺管理、权限控制

```
POST   /api/v1/auth/register      # 商家注册
POST   /api/v1/auth/login          # 登录 (返回 JWT)
POST   /api/v1/auth/refresh        # Token 刷新
GET    /api/v1/users/me            # 当前用户信息
PUT    /api/v1/users/me            # 更新用户信息
POST   /api/v1/shops               # 创建店铺
GET    /api/v1/shops               # 店铺列表
PUT    /api/v1/shops/:id           # 更新店铺
```

### 3.3 订单服务 (order)

**职责**: 订单 CRUD、状态机管理、Saga 分布式事务

**订单状态机**:

```
                    ┌─────────┐
                    │ 待发货   │ ← 用户下单
                    └────┬────┘
                         │ 商家确认
                    ┌────▼────┐
                    │ 备货中   │
                    └────┬────┘
                         │ 拣货完成
                    ┌────▼────┐
                    │ 待揽收   │
                    └────┬────┘
                         │ 快递揽收
              ┌──────────┼──────────┐
              │          │          │
         ┌────▼───┐ ┌───▼────┐ ┌───▼────┐
         │ 运输中  │ │ 派送中  │ │ 已签收  │
         └───┬────┘ └───┬────┘ └───┬────┘
             │          │          │
             └──────────┼──────────┘
                        │ 超时自动确认
                   ┌────▼────┐
                   │ 已完成   │
                   └─────────┘
                        
    ┌─────────┐     ┌─────────┐
    │ 已取消   │     │ 退货中   │ ← 从任意非终态可触发
    └─────────┘     └─────────┘
```

**Saga 编排** (以发货为例):

```
Saga: ProcessShipment
├── Step 1: 预占库存 (warehouse.ReserveStock)
│   └── Compensate: warehouse.ReleaseStock
├── Step 2: 创建发货单 (shipment.CreateShipment)
│   └── Compensate: shipment.CancelShipment
├── Step 3: 扣减库存 (warehouse.DeductStock)
│   └── Compensate: warehouse.UndoDeduct
├── Step 4: 更新订单状态 (order.UpdateStatus)
│   └── Compensate: order.RevertStatus
└── Step 5: 发送通知 (notify.Send)
    └── No compensate (通知失败不阻塞)
```

### 3.4 物流服务 (logistics)

**职责**: 物流轨迹查询、多平台聚合、电子面单生成

**物流商适配器模式**:

```go
// 统一物流商接口
type LogisticsProvider interface {
    QueryTrack(ctx context.Context, waybillNo string) (*TrackInfo, error)
    CreateWaybill(ctx context.Context, req *WaybillRequest) (*WaybillResponse, error)
    CancelWaybill(ctx context.Context, waybillNo string) error
    EstimateCost(ctx context.Context, req *CostEstimateRequest) (*CostEstimate, error)
    SubscribeTrack(ctx context.Context, waybillNo string, callback string) error
}

// 具体实现
type SFExpressProvider struct { ... }  // 顺丰
type ZTOExpressProvider struct { ... } // 中通
type YTOExpressProvider struct { ... } // 圆通
type STOExpressProvider struct { ... } // 申通
type YundaProvider struct { ... }      // 韵达
type JDLogisticsProvider struct { ... } // 京东
```

### 3.5 仓储服务 (warehouse)

**职责**: 库存管理、出入库、盘点、库存预警

核心操作全部通过 **Redis Lua 脚本** 保证原子性:

```lua
-- 库存预占 (原子操作)
-- KEYS[1]: stock:sku:{sku_id}:available
-- ARGV[1]: 预占数量, ARGV[2]: 订单号
local available = tonumber(redis.call('GET', KEYS[1]) or '0')
local reserved = tonumber(ARGV[1])
if available >= reserved then
    redis.call('DECRBY', KEYS[1], reserved)
    redis.call('HSET', 'stock:reserved:' .. ARGV[2], KEYS[1], reserved)
    return 1  -- 成功
else
    return 0  -- 库存不足
end
```

### 3.6 发货服务 (shipment)

**职责**: 发货决策、物流商比价、批量发货、发货单管理

**智能发货决策引擎**:

```
输入: 订单(收货地址, 重量, 体积, 时效要求)
      │
      ▼
┌─────────────────┐
│ 1. 物流商筛选    │  过滤: 覆盖区域、服务类型
├─────────────────┤
│ 2. 运费计算     │  计算各物流商运费
├─────────────────┤
│ 3. 时效预估     │  估计各物流商送达时间
├─────────────────┤
│ 4. 综合评分     │  score = w1*price + w2*time + w3*quality
├─────────────────┤
│ 5. 输出推荐     │  Top 3 方案 + 推荐理由
└─────────────────┘
```

### 3.7 退货服务 (return)

**职责**: 退货申请、审批流、质检、退款关联

```
退货状态机:
┌─────────┐    ┌─────────┐    ┌─────────┐    ┌─────────┐    ┌─────────┐
│ 待审核   │───▶│ 审核通过  │───▶│ 待收货   │───▶│ 质检中   │───▶│ 已完成   │
└─────────┘    └─────────┘    └─────────┘    └─────────┘    └─────────┘
     │              │
     ▼              ▼
┌─────────┐    ┌─────────┐
│ 审核拒绝  │    │ 已取消   │
└─────────┘    └─────────┘
```

### 3.8 通知服务 (notify)

**职责**: 多渠道消息推送、模板管理

| 渠道 | 场景 |
|------|------|
| 飞书 | 实时告警、异常通知 |
| 邮件 | 日报、周报、账单 |
| 短信 | 紧急异常、验证码 |
| WebSocket | 前端实时推送 |

### 3.9 分析服务 (analytics)

**职责**: 物流数据分析、报表、看板

- 物流时效分析 (各快递平均时效)
- 成本分析 (运费趋势、异常费用)
- 异常分析 (延迟率、丢件率、退货率)
- 物流商评分 (综合排名)

---

## 4. AI Agent 引擎

### 4.1 核心架构

```
┌──────────────────────────────────────────────────────────────┐
│                     AI Agent Engine                           │
│                                                               │
│  User Message                                                 │
│      │                                                        │
│      ▼                                                        │
│  ┌─────────┐     ┌──────────────┐     ┌──────────────────┐   │
│  │Planner  │────▶│  Tool Select │────▶│ Tool Executor    │   │
│  │意图分析  │     │ 工具匹配      │     │ 调用业务服务      │   │
│  └─────────┘     └──────────────┘     └────────┬─────────┘   │
│       │                                        │              │
│       │              ┌──────────────┐          │              │
│       │              │   Memory     │◀─────────┤              │
│       │              │ 短期/长期/画像│          │              │
│       │              └──────────────┘          │              │
│       │                                        │              │
│       ▼                                        ▼              │
│  ┌──────────────────────────────────────────────────────┐    │
│  │                    LLM (Decision)                     │    │
│  │  下一步: tool_call / final_answer / ask_clarification │    │
│  └──────────────────────────────────────────────────────┘    │
│       │                                                        │
│       ▼ (loop until final_answer or max_steps)                 │
│  ┌──────────────────────────────────────────────────────┐    │
│  │               Final Response (SSE Stream)             │    │
│  └──────────────────────────────────────────────────────┘    │
└──────────────────────────────────────────────────────────────┘
```

### 4.2 ReAct 循环实现

```go
// Agent 引擎核心
type AgentEngine struct {
    llm      llm.Client              // LLM 客户端
    tools    map[string]Tool         // 已注册工具
    memory   *MemoryManager          // 记忆管理器
    planner  *IntentPlanner          // 意图规划器
    maxSteps int                     // 最大步骤数(防死循环)
}

// ReAct 主循环
func (e *AgentEngine) Run(ctx context.Context, userID, sessionID, msg string) (<-chan *AgentEvent, error) {
    events := make(chan *AgentEvent, 10)
    go func() {
        defer close(events)
        
        // 1. 加载上下文
        history := e.memory.LoadShortTerm(ctx, sessionID)
        profile := e.memory.LoadUserProfile(ctx, userID)
        
        for step := 0; step < e.maxSteps; step++ {
            // 2. LLM 决策: tool_call | final_answer | ask
            decision := e.llm.Decide(ctx, &DecisionRequest{
                Message:    msg,
                History:    history,
                Tools:      e.buildToolSchemas(),
                Profile:    profile,
            })
            
            switch decision.Type {
            case "tool_call":
                events <- &AgentEvent{Type: "thinking", Content: decision.Thought}
                result := e.executeTool(ctx, decision)
                history = append(history, Turn{Role: "tool", Content: result})
                events <- &AgentEvent{Type: "tool_result", Content: result}
                
            case "final_answer":
                events <- &AgentEvent{Type: "answer", Content: decision.Content}
                e.memory.SaveShortTerm(ctx, sessionID, ...)
                return
                
            case "ask_clarification":
                events <- &AgentEvent{Type: "question", Content: decision.Content}
                return
            }
        }
        events <- &AgentEvent{Type: "error", Content: "超出最大推理步数"}
    }()
    return events, nil
}
```

### 4.3 业务工具集 (20 个)

#### 物流工具 (logistics)

| 工具名 | 功能 | 输入 | 输出 |
|--------|------|------|------|
| `query_logistics_track` | 查询物流轨迹 | waybill_no | TrackInfo[] |
| `batch_query_tracks` | 批量查询物流 | waybill_nos[] | Map[waybill, Track] |
| `create_e_waybill` | 生成电子面单 | order_id, provider | WaybillInfo |
| `cancel_waybill` | 取消电子面单 | waybill_no | Success |

#### 订单工具 (order)

| 工具名 | 功能 | 输入 | 输出 |
|--------|------|------|------|
| `query_order` | 查询订单详情 | order_id | OrderDetail |
| `list_orders` | 订单列表查询 | filters, page | OrderList |
| `update_order_status` | 更新订单状态 | order_id, status | Success |
| `get_order_statistics` | 订单统计 | date_range | Stats |

#### 发货工具 (shipment)

| 工具名 | 功能 | 输入 | 输出 |
|--------|------|------|------|
| `batch_ship` | 批量发货 | order_ids[], provider | ShipResult[] |
| `compare_shipping` | 物流比价 | order_id | CostEstimate[] |
| `recommend_provider` | 推荐物流商 | order_id | Recommendation |
| `get_shipment_detail` | 发货单详情 | shipment_id | ShipmentDetail |

#### 异常工具 (exception)

| 工具名 | 功能 | 输入 | 输出 |
|--------|------|------|------|
| `detect_abnormal_orders` | 异常订单检测 | date_range | AbnormalOrder[] |
| `get_exception_detail` | 异常详情 | exception_id | ExceptionDetail |
| `suggest_exception_resolution` | 异常处理建议 | exception_id | Resolution |

#### 仓储工具 (warehouse)

| 工具名 | 功能 | 输入 | 输出 |
|--------|------|------|------|
| `check_inventory` | 库存查询 | sku_id | InventoryInfo |
| `low_stock_alert` | 低库存预警 | threshold | LowStockItem[] |
| `get_warehouse_operations` | 出入库记录 | filters | Operation[] |

#### 分析工具 (analytics)

| 工具名 | 功能 | 输入 | 输出 |
|--------|------|------|------|
| `delivery_performance` | 配送时效分析 | provider, dates | PerformanceReport |
| `cost_analysis` | 运费成本分析 | date_range | CostReport |

### 4.4 三级记忆系统

```
┌──────────────────────────────────────────────┐
│              Memory Architecture              │
│                                               │
│  ┌──────────────────────────┐                │
│  │ Short-Term (Redis List)  │ ← 最近20轮对话  │
│  │ key: session:{id}:chat   │   Push/Trim    │
│  └──────────────────────────┘                │
│              │                                │
│              ▼ (摘要后异步存入)                 │
│  ┌──────────────────────────┐                │
│  │ Long-Term (Milvus)       │ ← 重要对话摘要   │
│  │ Collection: conversations│   向量检索召回   │
│  └──────────────────────────┘                │
│                                               │
│  ┌──────────────────────────┐                │
│  │ User Profile (MySQL)     │ ← 商家画像      │
│  │ 偏好物流商/品类/地址/习惯  │   Agent 引用    │
│  └──────────────────────────┘                │
└──────────────────────────────────────────────┘
```

### 4.5 典型对话场景

**场景1: 物流异常排查**

```
用户: "帮我看看最近3天有哪些异常订单"

Agent:
  Thought: 需要查询最近3天的异常订单
  Action: detect_abnormal_orders(date_range="2026-07-18~2026-07-21")
  
  Result: 发现 3 个异常:
  1. ORD-20260718-001 | 顺丰 | 运输超48h未更新
  2. ORD-20260719-008 | 中通 | 派送异常(地址不详)
  3. ORD-20260720-003 | 圆通 | 疑似丢件
  
用户: "第一个订单是什么情况?"

Agent:
  Thought: 查询订单详情 + 物流轨迹 + 异常建议
  Action: query_order("ORD-20260718-001")
  Action: query_logistics_track("SF1234567890")
  Action: suggest_exception_resolution("EXP001")
  
  Result: 
  📦 订单 ORD-20260718-001
  商品: iPhone 15 Pro Max ×1
  收货人: 张三 | 北京市朝阳区
  发货时间: 7月18日 10:30
  当前状态: 7月18日 22:00 到达【北京分拨中心】，后无更新(已超48h)
  
  💡 建议处理:
  1. 优先级: 🔴 高 — 超过48h未更新
  2. 联系顺丰客服 95338 查询
  3. 可先给客户发安抚消息(模板已生成)
  4. 如确认丢件，点击这里 → [补发/退款]
```

**场景2: 智能发货**

```
用户: "今天下午要发的订单，帮我选最合适的快递"

Agent:
  Thought: 先查待发货订单列表，然后逐个比价
  Action: list_orders(filters={"status":"待发货","delivery_deadline":"today"})
  → 找到 12 个待发货订单
  
  Action: 对每个订单调用 recommend_provider
  → 综合分析...
  
  Result:
  📊 今日发货建议 (12单)
  
  | 订单号 | 目的地 | 重量 | 推荐 | 运费 | 时效 |
  |--------|--------|------|------|------|------|
  | ORD-001 | 北京 | 2.3kg | 顺丰 | ¥18 | 1天 |
  | ORD-002 | 上海 | 0.8kg | 中通 | ¥8  | 2天 |
  | ORD-003 | 广州 | 5.1kg | 京东 | ¥22 | 1天 |
  ... 
  
  💰 总运费预估: ¥186 | 如全部用顺丰: ¥312 (省 ¥126)
  
  要一键批量发货吗? [确认发货]
```

### 4.6 System Prompt 模板

```
你是一个专业的电商物流管理助手，服务于中小型电商商家。

## 你的能力
- 查询和管理订单 & 物流信息
- 监控异常订单并给出处理建议
- 分析物流数据并提供优化建议
- 批量操作发货、退货等流程

## 交互原则
1. **主动发现**: 不只回答问题，主动提示风险和优化空间
2. **数据说话**: 所有结论基于真实数据，不编造
3. **可操作**: 建议附带具体操作入口，不只给方向
4. **简洁高效**: 用表格和结构化信息呈现，减少废话

## 当前商家信息
{user_profile}

## 对话历史
{history}
```

---

## 5. 核心数据模型

### 5.1 ER 图概览

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│    user      │     │     shop     │     │  user_profile│
│  用户/商家    │────▶│    店铺      │     │  AI 用户画像  │
└──────┬───────┘     └──────────────┘     └──────────────┘
       │
       │ 1:N
       ▼
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│    order     │────▶│  order_item  │     │  order_log   │
│    订单       │     │  订单商品     │     │  操作日志     │
└──────┬───────┘     └──────────────┘     └──────────────┘
       │
       │ 1:1
       ▼
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│   shipment   │────▶│  waybill     │     │  track_event │
│   发货单      │     │  运单        │     │  轨迹事件     │
└──────────────┘     └──────────────┘     └──────────────┘
       │
       ▼
┌──────────────┐     ┌──────────────┐
│   return     │     │  warehouse   │
│   退货单      │     │  仓储/库存    │
└──────────────┘     └──────────────┘
```

### 5.2 建表 DDL (核心表)

```sql
-- ==================== 用户与店铺 ====================

CREATE TABLE `user` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `username` VARCHAR(64) NOT NULL UNIQUE,
    `password_hash` VARCHAR(255) NOT NULL,
    `phone` VARCHAR(20) DEFAULT '',
    `email` VARCHAR(128) DEFAULT '',
    `avatar` VARCHAR(512) DEFAULT '',
    `role` TINYINT NOT NULL DEFAULT 1 COMMENT '1:商家 2:管理员',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '1:正常 2:禁用',
    `last_login_at` DATETIME,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_phone` (`phone`),
    INDEX `idx_email` (`email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

CREATE TABLE `shop` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `user_id` BIGINT UNSIGNED NOT NULL,
    `name` VARCHAR(128) NOT NULL,
    `logo` VARCHAR(512) DEFAULT '',
    `contact_name` VARCHAR(64) DEFAULT '',
    `contact_phone` VARCHAR(20) DEFAULT '',
    `address` JSON COMMENT '发货/退货地址',
    `status` TINYINT DEFAULT 1 COMMENT '1:正常 2:停用',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='店铺表';

-- ==================== 订单 ====================

CREATE TABLE `order` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `order_no` VARCHAR(32) NOT NULL UNIQUE COMMENT '订单编号',
    `shop_id` BIGINT UNSIGNED NOT NULL,
    `user_id` BIGINT UNSIGNED NOT NULL,
    `buyer_name` VARCHAR(64) NOT NULL COMMENT '收货人',
    `buyer_phone` VARCHAR(20) NOT NULL,
    `buyer_address` JSON NOT NULL COMMENT '收货地址JSON',
    `total_amount` DECIMAL(10,2) NOT NULL COMMENT '订单总额(分)',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '1:待发货 2:备货中 3:待揽收 4:运输中 5:派送中 6:已签收 7:已完成 8:已取消 9:退货中',
    `source` TINYINT NOT NULL DEFAULT 1 COMMENT '1:手动 2:AI助手 3:批量导入',
    `ai_session_id` VARCHAR(64) DEFAULT '' COMMENT 'AI对话Session(溯源)',
    `note` VARCHAR(512) DEFAULT '' COMMENT '备注',
    `paid_at` DATETIME COMMENT '支付时间',
    `shipped_at` DATETIME COMMENT '发货时间',
    `delivered_at` DATETIME COMMENT '签收时间',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_shop_id` (`shop_id`),
    INDEX `idx_status` (`status`),
    INDEX `idx_created_at` (`created_at`),
    INDEX `idx_ai_session` (`ai_session_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单表';

CREATE TABLE `order_item` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `order_id` BIGINT UNSIGNED NOT NULL,
    `product_name` VARCHAR(256) NOT NULL,
    `sku_code` VARCHAR(64) DEFAULT '',
    `spec` JSON COMMENT '规格(颜色/尺码)',
    `quantity` INT NOT NULL DEFAULT 1,
    `unit_price` DECIMAL(10,2) NOT NULL,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_order_id` (`order_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单商品表';

CREATE TABLE `order_log` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `order_id` BIGINT UNSIGNED NOT NULL,
    `from_status` TINYINT,
    `to_status` TINYINT NOT NULL,
    `operator` VARCHAR(64) NOT NULL COMMENT '操作人(AI/用户名)',
    `remark` VARCHAR(512) DEFAULT '',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_order_id` (`order_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单操作日志';

-- ==================== 发货与物流 ====================

CREATE TABLE `shipment` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `shipment_no` VARCHAR(32) NOT NULL UNIQUE COMMENT '发货单号',
    `shop_id` BIGINT UNSIGNED NOT NULL,
    `order_id` BIGINT UNSIGNED NOT NULL UNIQUE COMMENT '一个订单一个发货单',
    `provider_code` VARCHAR(32) NOT NULL COMMENT '物流商编码: SF/ZTO/YTO',
    `provider_name` VARCHAR(64) NOT NULL COMMENT '物流商名称',
    `shipping_fee` DECIMAL(10,2) NOT NULL DEFAULT 0 COMMENT '运费',
    `sender_address` JSON NOT NULL COMMENT '发货地址',
    `receiver_address` JSON NOT NULL COMMENT '收货地址',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '1:待揽收 2:已揽收 3:运输中 4:派送中 5:已签收 6:异常',
    `operator` VARCHAR(64) NOT NULL COMMENT '操作人',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_shop_id` (`shop_id`),
    INDEX `idx_status` (`status`),
    INDEX `idx_provider` (`provider_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='发货单表';

CREATE TABLE `waybill` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `shipment_id` BIGINT UNSIGNED NOT NULL,
    `waybill_no` VARCHAR(64) NOT NULL COMMENT '快递单号',
    `provider_code` VARCHAR(32) NOT NULL,
    `e_waybill_data` JSON COMMENT '电子面单原始数据',
    `print_status` TINYINT DEFAULT 0 COMMENT '0:未打印 1:已打印',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE INDEX `idx_waybill_no` (`waybill_no`),
    INDEX `idx_shipment_id` (`shipment_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='运单表';

CREATE TABLE `track_event` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `waybill_no` VARCHAR(64) NOT NULL,
    `status` VARCHAR(32) NOT NULL COMMENT '物流状态码',
    `status_desc` VARCHAR(256) NOT NULL COMMENT '状态描述',
    `location` VARCHAR(256) DEFAULT '' COMMENT '当前位置',
    `event_time` DATETIME NOT NULL COMMENT '事件时间',
    `raw_data` JSON COMMENT '原始数据',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_waybill_no` (`waybill_no`),
    INDEX `idx_event_time` (`event_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='物流轨迹事件表';

-- ==================== 异常管理 ====================

CREATE TABLE `shipment_exception` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `shipment_id` BIGINT UNSIGNED NOT NULL,
    `waybill_no` VARCHAR(64) NOT NULL,
    `exception_type` VARCHAR(32) NOT NULL COMMENT 'DELAY/LOST/DAMAGED/REJECTED/ADDRESS_ERROR',
    `exception_desc` VARCHAR(512) NOT NULL,
    `severity` TINYINT NOT NULL DEFAULT 1 COMMENT '1:低 2:中 3:高 4:紧急',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '1:待处理 2:处理中 3:已解决 4:已关闭',
    `resolution` VARCHAR(512) DEFAULT '' COMMENT '处理方案',
    `resolved_at` DATETIME,
    `detected_by` VARCHAR(32) NOT NULL COMMENT '检测来源: SYSTEM/AI/MANUAL',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_shipment_id` (`shipment_id`),
    INDEX `idx_status` (`status`),
    INDEX `idx_exception_type` (`exception_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='物流异常表';

-- ==================== 退货 ====================

CREATE TABLE `return_order` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `return_no` VARCHAR(32) NOT NULL UNIQUE,
    `order_id` BIGINT UNSIGNED NOT NULL,
    `shop_id` BIGINT UNSIGNED NOT NULL,
    `reason` VARCHAR(512) NOT NULL,
    `return_type` TINYINT NOT NULL COMMENT '1:退货退款 2:仅退款 3:换货',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '1:待审核 2:审核通过 3:审核拒绝 4:待收货 5:质检中 6:已完成 7:已取消',
    `refund_amount` DECIMAL(10,2) DEFAULT 0,
    `inspection_result` VARCHAR(512) DEFAULT '' COMMENT '质检结果',
    `operator` VARCHAR(64) DEFAULT '',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_order_id` (`order_id`),
    INDEX `idx_shop_id` (`shop_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='退货单表';

-- ==================== 库存 ====================

CREATE TABLE `warehouse` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `shop_id` BIGINT UNSIGNED NOT NULL,
    `name` VARCHAR(128) NOT NULL,
    `address` JSON,
    `status` TINYINT DEFAULT 1,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_shop_id` (`shop_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='仓库表';

CREATE TABLE `inventory` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `warehouse_id` BIGINT UNSIGNED NOT NULL,
    `sku_code` VARCHAR(64) NOT NULL,
    `product_name` VARCHAR(256) NOT NULL,
    `total_stock` INT NOT NULL DEFAULT 0 COMMENT '总库存',
    `available_stock` INT NOT NULL DEFAULT 0 COMMENT '可用库存(总-预占)',
    `reserved_stock` INT NOT NULL DEFAULT 0 COMMENT '预占库存',
    `low_stock_threshold` INT NOT NULL DEFAULT 10 COMMENT '低库存阈值',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE INDEX `idx_warehouse_sku` (`warehouse_id`, `sku_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='库存表';

CREATE TABLE `inventory_log` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `warehouse_id` BIGINT UNSIGNED NOT NULL,
    `sku_code` VARCHAR(64) NOT NULL,
    `change_type` VARCHAR(32) NOT NULL COMMENT 'IN/OUT/RESERVE/RELEASE/ADJUST',
    `change_qty` INT NOT NULL COMMENT '变化量(正=入库,负=出库)',
    `after_qty` INT NOT NULL COMMENT '变化后数量',
    `ref_order_no` VARCHAR(64) DEFAULT '' COMMENT '关联订单号',
    `operator` VARCHAR(64) NOT NULL,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_warehouse_sku` (`warehouse_id`, `sku_code`),
    INDEX `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='库存流水表';

-- ==================== AI 会话 ====================

CREATE TABLE `ai_session` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `session_id` VARCHAR(64) NOT NULL UNIQUE,
    `user_id` BIGINT UNSIGNED NOT NULL,
    `title` VARCHAR(256) DEFAULT '' COMMENT '会话标题(AI自动生成)',
    `intent_tags` JSON COMMENT '意图标签',
    `message_count` INT DEFAULT 0 COMMENT '消息数量',
    `result_type` TINYINT DEFAULT 0 COMMENT '0:对话 1:创建订单 2:发货 3:异常处理 4:数据查询',
    `result_data` JSON COMMENT '操作结果JSON',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_user_id` (`user_id`),
    INDEX `idx_session_id` (`session_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='AI会话表';

CREATE TABLE `user_profile` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `user_id` BIGINT UNSIGNED NOT NULL UNIQUE,
    `preferred_providers` JSON COMMENT '偏好物流商',
    `frequent_addresses` JSON COMMENT '常用发货地址',
    `product_categories` JSON COMMENT '主营品类',
    `usage_habits` JSON COMMENT '使用习惯',
    `embedding` JSON COMMENT '用户画像向量',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户AI画像表';
```

---

## 6. API 设计

### 6.1 通用约定

```yaml
Base URL: /api/v1
Auth: Bearer {jwt_token}
Content-Type: application/json

Response Format:
{
  "code": 0,           # 0=成功, 非0=错误码
  "message": "success",
  "data": { ... },     # 业务数据
  "request_id": "uuid" # 请求追踪ID
}

Pagination:
{
  "page": 1,
  "page_size": 20,
  "total": 156,
  "data": [...]
}
```

### 6.2 核心 API 端点

```yaml
# ========== AI Agent (核心交互) ==========
POST   /api/v1/agent/chat              # 创建对话 (SSE 流式)
GET    /api/v1/agent/sessions          # 会话列表
GET    /api/v1/agent/sessions/:id      # 会话详情
DELETE /api/v1/agent/sessions/:id      # 删除会话

# ========== 订单管理 ==========
GET    /api/v1/orders                  # 订单列表 (筛选/分页)
GET    /api/v1/orders/:id              # 订单详情
PUT    /api/v1/orders/:id/status       # 更新订单状态
GET    /api/v1/orders/:id/logs         # 订单操作日志
POST   /api/v1/orders/batch-status     # 批量更新状态

# ========== 发货管理 ==========
POST   /api/v1/shipments               # 创建发货单
GET    /api/v1/shipments               # 发货单列表
GET    /api/v1/shipments/:id           # 发货单详情
POST   /api/v1/shipments/batch         # 批量发货
POST   /api/v1/shipments/compare       # 物流比价
POST   /api/v1/shipments/recommend     # 智能推荐物流商

# ========== 物流追踪 ==========
GET    /api/v1/logistics/track/:waybill_no     # 轨迹查询
POST   /api/v1/logistics/batch-track           # 批量查询
POST   /api/v1/logistics/waybill               # 生成电子面单
DELETE /api/v1/logistics/waybill/:id           # 取消面单

# ========== 异常管理 ==========
GET    /api/v1/exceptions               # 异常列表
GET    /api/v1/exceptions/:id           # 异常详情
PUT    /api/v1/exceptions/:id/resolve   # 处理异常
GET    /api/v1/exceptions/summary       # 异常汇总统计

# ========== 退货管理 ==========
GET    /api/v1/returns                  # 退货列表
GET    /api/v1/returns/:id              # 退货详情
POST   /api/v1/returns/:id/approve      # 审核退货
POST   /api/v1/returns/:id/inspect      # 质检结果
PUT    /api/v1/returns/:id/status       # 更新状态

# ========== 库存管理 ==========
GET    /api/v1/inventory                # 库存列表
GET    /api/v1/inventory/:sku_code      # 库存详情
GET    /api/v1/inventory/low-stock      # 低库存预警
GET    /api/v1/inventory/logs           # 库存流水

# ========== 数据分析 ==========
GET    /api/v1/analytics/delivery-time  # 配送时效分析
GET    /api/v1/analytics/cost           # 运费成本分析
GET    /api/v1/analytics/exception-rate # 异常率分析
GET    /api/v1/analytics/provider-score # 物流商评分
GET    /api/v1/analytics/dashboard      # 综合看板数据

# ========== 物流商管理 ==========
GET    /api/v1/providers                # 物流商列表
GET    /api/v1/providers/:code          # 物流商详情
PUT    /api/v1/providers/:code/config   # 配置物流商(API Key等)

# ========== 通知 ==========
GET    /api/v1/notifications            # 通知列表
PUT    /api/v1/notifications/:id/read   # 标记已读
PUT    /api/v1/notifications/settings   # 通知偏好设置
```

---

## 7. 前端设计

### 7.1 页面结构

```
/                          # 首页 (仪表盘看板)
/login                     # 登录
/dashboard                 # 数据看板
/orders                    # 订单管理
/orders/:id                # 订单详情
/shipments                 # 发货管理
/shipments/batch           # 批量发货
/logistics/:waybill        # 物流轨迹详情
/exceptions                # 异常管理
/returns                   # 退货管理
/warehouse                 # 库存管理
/analytics                 # 数据分析
/settings                  # 设置
/chat                      # AI 助手对话 (独立全屏)
```

### 7.2 AI 对话面板 (嵌入式)

```
┌──────────────────────────────────────┐
│  📊 物流管理看板          [AI助手 💬] │
│                                      │
│  ┌─异常概览──┬──发货统计──┐          │
│  │ 🔴3个异常 │ 📦12单待发 │          │
│  └──────────┴───────────┘          │
│                                      │
│  ┌──────────────────────────────┐   │
│  │ 最近订单列表                  │   │
│  └──────────────────────────────┘   │
│                                      │
│  ┌── AI 对话 ──────────────────┐   │
│  │ 🤖 发现3个异常订单需要处理:   │   │
│  │                             │   │
│  │ 🔴 ORD-001 超48h未更新      │   │
│  │    [查看] [联系快递] [补发]  │   │
│  │                             │   │
│  │ 💬 输入你的问题...           │   │
│  └─────────────────────────────┘   │
└──────────────────────────────────────┘
```

### 7.3 组件树

```
App
├── Layout
│   ├── Sidebar (导航)
│   ├── Header (用户信息/通知)
│   └── AIChatDrawer (右侧对话抽屉)
├── Dashboard
│   ├── StatsCards (统计卡片)
│   ├── ExceptionAlertList (异常告警)
│   ├── PendingShipmentList (待发货)
│   └── DeliveryTrendChart (趋势图)
├── OrderManagement
│   ├── OrderTable (订单表格)
│   ├── OrderFilter (高级筛选)
│   ├── OrderDetail (详情抽屉)
│   └── BatchOperation (批量操作)
├── ShipmentManagement
│   ├── ShipmentCompare (比价面板)
│   └── BatchShipForm (批量发货表单)
├── LogisticsTracking
│   ├── TrackTimeline (轨迹时间线)
│   └── TrackMap (地图轨迹)
├── ExceptionManagement
│   ├── ExceptionTable
│   └── ResolutionPanel (处理面板)
├── Analytics
│   ├── TimeRangeFilter
│   ├── PerformanceChart
│   ├── CostChart
│   └── ProviderRanking
└── AIChat
    ├── ChatMessageList (消息列表)
    ├── ToolCallCard (工具调用卡片)
    ├── ActionButton (操作按钮)
    └── ChatInput (输入框+快捷指令)
```

---

## 8. 技术选型

### 8.1 后端技术栈

| 类别 | 选型 | 版本 | 理由 |
|------|------|------|------|
| **语言** | Go | 1.22+ | 高性能、协程天然适合 IO 密集型 Agent 调用 |
| **HTTP 框架** | Gin | 1.10+ | 性能好、生态成熟 |
| **ORM** | GORM | 2.0+ | Go 最主流 ORM |
| **RPC** | gRPC | 1.64+ | 服务间高性能通信 |
| **消息队列** | Kafka | 3.6+ | 高吞吐、持久化、异步解耦 |
| **数据库** | MySQL | 8.0+ | 业务数据主存储 |
| **缓存** | Redis | 7.2+ | 会话/库存预占/限流/短期记忆 |
| **搜索引擎** | Elasticsearch | 8.x | 订单/物流全文搜索 |
| **向量数据库** | Milvus | 2.4+ | Agent 长期记忆/语义检索 |
| **对象存储** | MinIO | latest | 面单/文件存储 (S3兼容) |
| **配置管理** | Viper | 1.19+ | 多环境配置 |
| **日志** | Zap | 1.27+ | 高性能结构化日志 |
| **链路追踪** | OpenTelemetry | 1.28+ | 分布式追踪 |

### 8.2 AI/LLM 技术栈

| 类别 | 选型 | 理由 |
|------|------|------|
| **主力模型** | DeepSeek-V3 | 性价比最高、中文强、128K上下文 |
| **复杂推理** | DeepSeek-R1 | 多步规划 + 工具调用 |
| **Embedding** | BGE-M3 | 多语言语义向量、1024维 |
| **本地降级** | Qwen2.5-14B-GGUF | llama.cpp 本地运行兜底 |
| **流式协议** | SSE | 浏览器原生支持、Gin 兼容好 |

### 8.3 前端技术栈

| 类别 | 选型 | 版本 | 理由 |
|------|------|------|------|
| **框架** | Next.js | 14+ | App Router、SSR、React生态 |
| **UI 库** | shadcn/ui | latest | 高质量可定制组件 |
| **状态管理** | Zustand | 5+ | 轻量无模板 |
| **请求** | React Query | 5+ | 缓存/重试/乐观更新 |
| **图表** | Recharts | 2+ | React 原生、声明式 |
| **样式** | Tailwind CSS | 3.4+ | 原子化 CSS |
| **AI 对话** | Vercel AI SDK | 3+ | SSE 流式、工具调用渲染 |

### 8.4 DevOps

| 类别 | 选型 |
|------|------|
| **容器化** | Docker + Docker Compose |
| **编排** | Kubernetes (Phase 5) |
| **CI/CD** | GitHub Actions |
| **监控** | Prometheus + Grafana |
| **日志收集** | ELK Stack |

---

## 9. 实施路线

### Phase 1: 基础设施 (第1-2周)

```
目标: Monorepo 骨架 + 用户服务 + 订单服务 + Docker

任务:
□ Go Module 初始化, Monorepo 目录创建
□ pkg/ 共享库: config, db, logger, errs, auth
□ Proto 定义: user, order, common
□ 用户服务: 注册/登录/JWT
□ 订单服务: CRUD + 状态机骨架
□ MySQL 表结构迁移脚本
□ Docker Compose: MySQL + Redis + 各服务
□ Makefile: build/run/test/migrate
```

### Phase 2: 核心业务 (第3-5周)

```
目标: 物流/发货/仓储/异常/退货/通知全链路

任务:
□ 物流服务: 物流商适配器 + 轨迹查询 + 电子面单
□ 仓储服务: 库存预占/扣减/释放 (Redis Lua)
□ 发货服务: 批量发货 + 物流比价引擎
□ 异常管理: 异常检测规则 + 处理流程
□ 退货服务: 审批流 + 质检 + 退款关联
□ 通知服务: 飞书/邮件多渠道推送
□ 订单 Saga: 分布式事务编排
□ 单元测试 + 集成测试
```

### Phase 3: AI Agent 引擎 (第6-8周)

```
目标: ReAct 引擎 + 20个工具 + 记忆系统 + 前端对话

任务:
□ LLM Client: DeepSeek/OpenAI 统一接口 + 流式
□ Agent Engine: ReAct 循环 + 意图规划
□ Tool Registry: 20个业务工具注册/调用
□ Memory: Redis 短期 + Milvus 长期 + MySQL 画像
□ System Prompt 模板 + Few-shot 示例
□ SSE 对话接口: 流式响应 + 工具调用事件
□ AI Session 管理: 会话存储/恢复/转化追踪
□ 前端 AI Chat: 对话组件 + 工具调用卡片
□ Agent 测试: 场景测试用例 + 幻觉校验
```

### Phase 4: 前端 + 分析 (第9-10周)

```
目标: 完整前端 + 数据看板 + AI 深度融合

任务:
□ Next.js 项目初始化 + 页面路由
□ 仪表盘: 统计卡片 + 异常告警 + 图表
□ 订单管理: 列表/详情/筛选/批量操作
□ 发货管理: 比价面板 + 批量发货表单
□ 物流轨迹: 时间线 + 地图
□ 数据分析: 时效/成本/异常率/物流商排名
□ AI Chat Drawer: 嵌入式对话面板
□ Agent 触发的操作按钮集成
```

### Phase 5: 生产化 (第11-12周)

```
目标: K8s + 监控 + 压测 + 文档

任务:
□ Kubernetes 部署清单
□ Prometheus + Grafana 监控
□ 日志收集 (ELK)
□ 压力测试 (wrk/k6)
□ API 文档 (Swagger)
□ 用户手册 + 部署文档
□ CI/CD Pipeline
□ 安全审计
```

---

## 10. 部署与运维

### 10.1 Docker Compose (开发/测试环境)

```yaml
services:
  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: root123
      MYSQL_DATABASE: ecommerce
    ports: ["3306:3306"]
    volumes: [mysql_data:/var/lib/mysql]

  redis:
    image: redis:7.2-alpine
    ports: ["6379:6379"]

  kafka:
    image: bitnami/kafka:3.6
    ports: ["9092:9092"]

  milvus:
    image: milvusdb/milvus:v2.4.0
    ports: ["19530:19530"]

  gateway:
    build: ./cmd/gateway
    ports: ["8080:8080"]
    depends_on: [mysql, redis]

  user-service:
    build: ./cmd/user
    depends_on: [mysql]

  # ... 其他服务
```

### 10.2 降级策略

| 风险场景 | 降级方案 |
|----------|----------|
| LLM 不可用 | Qwen-GGUF 本地模型 → 关键词匹配 + 固定回复模板 |
| Redis 故障 | 库存查询切 MySQL 直操、会话存内存 |
| Kafka 故障 | 通知降级为同步调用，异步事件积压 |
| Milvus 不可用 | ES kNN 降级，或纯关键词检索 |
| 物流商 API 超时 | 使用最近一次缓存的数据 (TTL 30min) |
| AI 幻觉 | 工具调用返回携带 `source` 字段校验 |
| 数据库故障 | 读写分离 + 从库自动切换 |

### 10.3 监控指标

```
业务指标:
  - 订单处理量 (QPS)
  - Agent 对话量 / 转化率
  - 异常订单检测率 / 处理时效
  - 物流商 API 调用成功率

系统指标:
  - 各服务 P99 延迟
  - CPU / Memory / Goroutine
  - DB 连接池使用率
  - LLM Token 消耗

告警规则:
  - Agent 推理超过 5 步 (可能死循环)
  - LLM API 成功率 < 95%
  - 物流商 API 超时率 > 10%
  - 异常订单 1h 内未处理
```

---

## 附录

### A. 架构决策记录 (ADR)

| ID | 决策 | 理由 |
|----|------|------|
| ADR-001 | Monorepo 而非多仓库 | 项目初期服务少、共享代码多、部署简单 |
| ADR-002 | gRPC 服务间通信 | 性能优于 HTTP、强类型契约、流式支持 |
| ADR-003 | Kafka 而非 RabbitMQ | 更高吞吐、持久化更强、支持重放 |
| ADR-004 | DeepSeek 而非 GPT-4o | 成本低 90%、中文能力好、不依赖外网 |
| ADR-005 | 库存用 Redis Lua | 原子性保证、高并发、无需分布式锁 |
| ADR-006 | SSE 而非 WebSocket | 单向流足够、实现简单、浏览器原生 |

### B. 扩展方向 (Phase 6+)

- 采购管理模块
- 客户管理 (CRM) 模块
- 多平台订单聚合 (淘宝/京东/拼多多)
- 多语言支持 (跨境电商)
- 移动端 App (React Native)
- RAG 知识库 (物流规则/政策问答)

---

> **文档维护**: 本文档随项目迭代持续更新。重大架构变更需同步更新 ADR。
