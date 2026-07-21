package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// ==================== 核心类型 ====================

// Role 消息角色
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// Message 对话消息
type Message struct {
	Role       Role       `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

// ToolCall LLM 工具调用
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"` // "function"
	Function FunctionCall `json:"function"`
}

// FunctionCall 函数调用
type FunctionCall struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

// ==================== 工具定义 ====================

// Tool 业务工具接口
type Tool interface {
	// Name 工具名称
	Name() string
	// Description 工具描述 (给 LLM 看的)
	Description() string
	// Schema 参数 JSON Schema
	Schema() map[string]any
	// Execute 执行工具
	Execute(ctx context.Context, args json.RawMessage) (*ToolResult, error)
}

// ToolResult 工具执行结果
type ToolResult struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
	Source  string `json:"source"` // 数据来源标识 (用于防幻觉校验)
}

// ==================== Agent 事件 ====================

// AgentEventType 事件类型
type AgentEventType string

const (
	EventThinking   AgentEventType = "thinking"    // Agent 正在思考
	EventToolCall   AgentEventType = "tool_call"   // 正在调用工具
	EventToolResult AgentEventType = "tool_result" // 工具返回结果
	EventAnswer     AgentEventType = "answer"      // 最终回答 (流式)
	EventQuestion   AgentEventType = "question"    // 需要用户澄清
	EventError      AgentEventType = "error"       // 出错
	EventDone       AgentEventType = "done"        // 对话结束
)

// AgentEvent Agent 事件
type AgentEvent struct {
	Type       AgentEventType `json:"type"`
	Content    string         `json:"content"`
	ToolName   string         `json:"tool_name,omitempty"`
	ToolResult *ToolResult    `json:"tool_result,omitempty"`
	Step       int            `json:"step"`
	Timestamp  time.Time      `json:"timestamp"`
}

// ==================== 决策结果 ====================

// Decision LLM 决策结果
type Decision struct {
	Type      string     `json:"type"` // "tool_call" | "final_answer" | "ask_clarification"
	Thought   string     `json:"thought"`
	Content   string     `json:"content"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
}

// ==================== LLM 客户端接口 ====================

// LLMClient LLM 统一接口
type LLMClient interface {
	// Decide 决策 (非流式，用于 Agent 内部推理)
	Decide(ctx context.Context, req *DecisionRequest) (*Decision, error)

	// ChatStream 流式对话 (用于最终回答)
	ChatStream(ctx context.Context, messages []Message, tools []map[string]any) (<-chan *StreamChunk, error)
}

// DecisionRequest 决策请求
type DecisionRequest struct {
	Messages    []Message        `json:"messages"`
	Tools       []map[string]any `json:"tools"`
	UserProfile *UserProfile     `json:"user_profile,omitempty"`
	MaxSteps    int              `json:"-"`
	CurrentStep int              `json:"-"`
}

// StreamChunk 流式响应块
type StreamChunk struct {
	Content   string     `json:"content"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	Done      bool       `json:"done"`
	Error     error      `json:"error,omitempty"`
}

// ==================== 记忆系统 ====================

// MemoryManager 记忆管理器
type MemoryManager interface {
	// LoadShortTerm 加载短期记忆 (最近N轮对话)
	LoadShortTerm(ctx context.Context, sessionID string) ([]Message, error)
	// SaveShortTerm 保存短期记忆
	SaveShortTerm(ctx context.Context, sessionID string, messages ...Message) error
	// SummarizeAndArchive 摘要后存入长期记忆
	SummarizeAndArchive(ctx context.Context, sessionID string, importantMessages []Message) error
	// LoadUserProfile 加载用户画像
	LoadUserProfile(ctx context.Context, userID uint64) (*UserProfile, error)
	// UpdateUserProfile 更新用户画像
	UpdateUserProfile(ctx context.Context, userID uint64, profile *UserProfile) error
}

// UserProfile 用户画像
type UserProfile struct {
	UserID             uint64   `json:"user_id"`
	PreferredProviders []string `json:"preferred_providers"` // 偏好物流商
	FrequentAddresses  []string `json:"frequent_addresses"`  // 常用地址
	ProductCategories  []string `json:"product_categories"`  // 主营品类
	UsageHabits        string   `json:"usage_habits"`        // 使用习惯描述
}

// ==================== Tool Registry ====================

// ToolRegistry 工具注册中心
type ToolRegistry struct {
	tools map[string]Tool
}

func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{tools: make(map[string]Tool)}
}

func (r *ToolRegistry) Register(t Tool) {
	r.tools[t.Name()] = t
}

func (r *ToolRegistry) Get(name string) (Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

func (r *ToolRegistry) List() []Tool {
	list := make([]Tool, 0, len(r.tools))
	for _, t := range r.tools {
		list = append(list, t)
	}
	return list
}

func (r *ToolRegistry) Schemas() []map[string]any {
	schemas := make([]map[string]any, 0, len(r.tools))
	for _, t := range r.tools {
		schemas = append(schemas, t.Schema())
	}
	return schemas
}

// ==================== Agent Engine ====================

// AgentConfig Agent 配置
type AgentConfig struct {
	MaxSteps            int           // 最大推理步数 (默认10)
	ToolTimeout         time.Duration // 单次工具调用超时 (默认30s)
	ShortTermSize       int           // 短期记忆轮数 (默认20)
	EnableParallelTools bool          // 是否启用并行工具调用
}

// DefaultAgentConfig 默认配置
func DefaultAgentConfig() AgentConfig {
	return AgentConfig{
		MaxSteps:            10,
		ToolTimeout:         30 * time.Second,
		ShortTermSize:       20,
		EnableParallelTools: false,
	}
}

// AgentEngine ReAct Agent 引擎
type AgentEngine struct {
	llm    LLMClient
	tools  *ToolRegistry
	memory MemoryManager
	config AgentConfig
}

// NewAgentEngine 创建 Agent 引擎
func NewAgentEngine(llm LLMClient, tools *ToolRegistry, memory MemoryManager, cfg AgentConfig) *AgentEngine {
	return &AgentEngine{
		llm:    llm,
		tools:  tools,
		memory: memory,
		config: cfg,
	}
}

// Run 执行 ReAct 循环 (返回事件流)
func (e *AgentEngine) Run(ctx context.Context, userID uint64, sessionID string, userMsg string) (<-chan *AgentEvent, error) {
	events := make(chan *AgentEvent, 10)

	go func() {
		defer close(events)

		// 1. 加载上下文
		history, err := e.memory.LoadShortTerm(ctx, sessionID)
		if err != nil {
			e.sendEvent(events, &AgentEvent{Type: EventError, Content: "加载会话历史失败"})
			return
		}

		profile, err := e.memory.LoadUserProfile(ctx, userID)
		if err != nil {
			// 画像加载失败不阻塞，用空画像继续
			profile = &UserProfile{UserID: userID}
		}

		// 2. 追加用户消息
		userMessage := Message{Role: RoleUser, Content: userMsg}
		history = append(history, userMessage)

		// 3. ReAct 循环
		for step := 0; step < e.config.MaxSteps; step++ {
			select {
			case <-ctx.Done():
				e.sendEvent(events, &AgentEvent{Type: EventError, Content: "请求已取消"})
				return
			default:
			}

			// 3a. LLM 决策
			decision, err := e.llm.Decide(ctx, &DecisionRequest{
				Messages:    history,
				Tools:       e.tools.Schemas(),
				UserProfile: profile,
				MaxSteps:    e.config.MaxSteps,
				CurrentStep: step,
			})
			if err != nil {
				e.sendEvent(events, &AgentEvent{Type: EventError, Content: fmt.Sprintf("LLM调用失败: %v", err)})
				return
			}

			switch decision.Type {
			case "tool_call":
				// 发送思考事件
				e.sendEvent(events, &AgentEvent{
					Type:    EventThinking,
					Content: decision.Thought,
					Step:    step,
				})

				// 执行工具调用
				for _, tc := range decision.ToolCalls {
					e.sendEvent(events, &AgentEvent{
						Type:     EventToolCall,
						Content:  fmt.Sprintf("调用工具: %s", tc.Function.Name),
						ToolName: tc.Function.Name,
						Step:     step,
					})

					result := e.executeTool(ctx, tc)
					e.sendEvent(events, &AgentEvent{
						Type:       EventToolResult,
						Content:    fmt.Sprintf("工具 %s 返回结果", tc.Function.Name),
						ToolName:   tc.Function.Name,
						ToolResult: result,
						Step:       step,
					})

					// 结果追加到历史
					resultJSON, _ := json.Marshal(result)
					history = append(history, Message{
						Role:       RoleTool,
						Content:    string(resultJSON),
						ToolCallID: tc.ID,
					})
				}

			case "final_answer":
				e.sendEvent(events, &AgentEvent{
					Type:    EventAnswer,
					Content: decision.Content,
					Step:    step,
				})

				// 保存对话历史
				history = append(history, Message{Role: RoleAssistant, Content: decision.Content})
				e.memory.SaveShortTerm(ctx, sessionID, history...)

				e.sendEvent(events, &AgentEvent{Type: EventDone, Step: step})
				return

			case "ask_clarification":
				e.sendEvent(events, &AgentEvent{
					Type:    EventQuestion,
					Content: decision.Content,
					Step:    step,
				})
				e.sendEvent(events, &AgentEvent{Type: EventDone, Step: step})
				return
			}
		}

		// 超过最大步数
		e.sendEvent(events, &AgentEvent{
			Type:    EventError,
			Content: fmt.Sprintf("推理超过最大步数(%d), 请简化问题重新提问", e.config.MaxSteps),
		})
	}()

	return events, nil
}

// executeTool 执行工具调用
func (e *AgentEngine) executeTool(ctx context.Context, tc ToolCall) *ToolResult {
	tool, ok := e.tools.Get(tc.Function.Name)
	if !ok {
		return &ToolResult{
			Success: false,
			Error:   fmt.Sprintf("工具 %s 不存在", tc.Function.Name),
			Source:  "agent",
		}
	}

	toolCtx, cancel := context.WithTimeout(ctx, e.config.ToolTimeout)
	defer cancel()

	result, err := tool.Execute(toolCtx, tc.Function.Arguments)
	if err != nil {
		return &ToolResult{
			Success: false,
			Error:   err.Error(),
			Source:  tool.Name(),
		}
	}

	return result
}

// sendEvent 安全发送事件
func (e *AgentEngine) sendEvent(ch chan<- *AgentEvent, event *AgentEvent) {
	event.Timestamp = time.Now()
	select {
	case ch <- event:
	default:
		// channel 满了，丢弃 (避免阻塞)
	}
}
