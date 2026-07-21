package provider

import "context"

// TrackInfo 物流轨迹
type TrackInfo struct {
	WaybillNo  string       `json:"waybill_no"`
	Status     string       `json:"status"`
	StatusDesc string       `json:"status_desc"`
	Events     []TrackEvent `json:"events"`
}

// TrackEvent 轨迹事件
type TrackEvent struct {
	Status     string `json:"status"`
	StatusDesc string `json:"status_desc"`
	Location   string `json:"location"`
	EventTime  string `json:"event_time"`
}

// CostEstimate 费用估算
type CostEstimate struct {
	ProviderCode  string  `json:"provider_code"`
	ProviderName  string  `json:"provider_name"`
	Cost          float64 `json:"cost"`
	EstimatedDays int     `json:"estimated_days"`
}

// LogisticsProvider 物流商统一接口
type LogisticsProvider interface {
	Code() string
	Name() string
	QueryTrack(ctx context.Context, waybillNo string) (*TrackInfo, error)
	EstimateCost(ctx context.Context, from, to string, weight float64) (*CostEstimate, error)
}

// ProviderRegistry 物流商注册中心
type ProviderRegistry struct {
	providers map[string]LogisticsProvider
}

func NewProviderRegistry() *ProviderRegistry {
	return &ProviderRegistry{providers: make(map[string]LogisticsProvider)}
}

func (r *ProviderRegistry) Register(p LogisticsProvider) {
	r.providers[p.Code()] = p
}

func (r *ProviderRegistry) Get(code string) (LogisticsProvider, bool) {
	p, ok := r.providers[code]
	return p, ok
}

func (r *ProviderRegistry) ListAll() []LogisticsProvider {
	list := make([]LogisticsProvider, 0, len(r.providers))
	for _, p := range r.providers {
		list = append(list, p)
	}
	return list
}

// ==================== 模拟物流商实现 ====================

type MockProvider struct {
	code          string
	name          string
	baseCost      float64 // 基础运费
	costPerKg     float64 // 每公斤加价
	estimatedDays int     // 预估天数
}

func NewMockProvider(code, name string, baseCost, costPerKg float64, days int) *MockProvider {
	return &MockProvider{code: code, name: name, baseCost: baseCost, costPerKg: costPerKg, estimatedDays: days}
}

func (p *MockProvider) Code() string { return p.code }
func (p *MockProvider) Name() string { return p.name }

func (p *MockProvider) QueryTrack(ctx context.Context, waybillNo string) (*TrackInfo, error) {
	return &TrackInfo{
		WaybillNo:  waybillNo,
		Status:     "运输中",
		StatusDesc: "快递正在运输中",
		Events: []TrackEvent{
			{Status: "已揽收", StatusDesc: "快递已揽收", Location: "发货地", EventTime: "2026-07-21 10:00"},
		},
	}, nil
}

func (p *MockProvider) EstimateCost(ctx context.Context, from, to string, weight float64) (*CostEstimate, error) {
	return &CostEstimate{
		ProviderCode:  p.code,
		ProviderName:  p.name,
		Cost:          p.baseCost + weight*p.costPerKg,
		EstimatedDays: p.estimatedDays,
	}, nil
}
