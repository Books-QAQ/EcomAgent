package tool

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/ai-agent/engine"
)

// ==================== 物流轨迹查询工具 ====================

type QueryTrackTool struct {
	// 可以注入 logistics service gRPC client
}

func (t *QueryTrackTool) Name() string { return "query_logistics_track" }

func (t *QueryTrackTool) Description() string {
	return "查询指定快递单号的物流轨迹信息。返回物流状态和所有轨迹事件。"
}

func (t *QueryTrackTool) Schema() map[string]any {
	return map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        "query_logistics_track",
			"description": t.Description(),
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"waybill_no": map[string]any{
						"type":        "string",
						"description": "快递单号",
					},
					"provider_code": map[string]any{
						"type":        "string",
						"description": "物流商编码, 如 SF(顺丰), ZTO(中通), YTO(圆通), 可选",
					},
				},
				"required": []string{"waybill_no"},
			},
		},
	}
}

func (t *QueryTrackTool) Execute(ctx context.Context, args json.RawMessage) (*engine.ToolResult, error) {
	var params struct {
		WaybillNo    string `json:"waybill_no"`
		ProviderCode string `json:"provider_code"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	// TODO: 调用 logistics service gRPC
	result := map[string]any{
		"waybill_no":     params.WaybillNo,
		"current_status": "运输中",
		"events": []map[string]string{
			{"time": "2026-07-21 08:00", "status": "已揽收", "location": "深圳市南山区"},
			{"time": "2026-07-21 12:00", "status": "运输中", "location": "广州分拨中心"},
		},
	}

	return &engine.ToolResult{
		Success: true,
		Data:    result,
		Source:  "logistics_service",
	}, nil
}

// ==================== 订单查询工具 ====================

type QueryOrderTool struct{}

func (t *QueryOrderTool) Name() string { return "query_order" }

func (t *QueryOrderTool) Description() string {
	return "查询指定订单的详细信息，包括订单状态、商品、收货地址等。"
}

func (t *QueryOrderTool) Schema() map[string]any {
	return map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        "query_order",
			"description": t.Description(),
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"order_id": map[string]any{
						"type":        "string",
						"description": "订单ID或订单编号",
					},
				},
				"required": []string{"order_id"},
			},
		},
	}
}

func (t *QueryOrderTool) Execute(ctx context.Context, args json.RawMessage) (*engine.ToolResult, error) {
	var params struct {
		OrderID string `json:"order_id"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	// TODO: 调用 order service gRPC
	result := map[string]any{
		"order_id":     params.OrderID,
		"status":       "待发货",
		"buyer_name":   "张三",
		"buyer_phone":  "138****1234",
		"address":      "北京市朝阳区某某街道",
		"total_amount": 299.00,
		"items": []map[string]any{
			{"product_name": "iPhone 15手机壳", "quantity": 1, "price": 29.00},
		},
	}

	return &engine.ToolResult{
		Success: true,
		Data:    result,
		Source:  "order_service",
	}, nil
}

// ==================== 订单列表工具 ====================

type ListOrdersTool struct{}

func (t *ListOrdersTool) Name() string { return "list_orders" }

func (t *ListOrdersTool) Description() string {
	return "查询订单列表，可按状态、日期筛选。返回分页结果。"
}

func (t *ListOrdersTool) Schema() map[string]any {
	return map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        "list_orders",
			"description": t.Description(),
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"status": map[string]any{
						"type":        "string",
						"description": "订单状态筛选: 待发货/备货中/待揽收/运输中/派送中/已签收/已完成/已取消/退货中",
					},
					"start_date": map[string]any{
						"type":        "string",
						"description": "开始日期, 格式 YYYY-MM-DD",
					},
					"end_date": map[string]any{
						"type":        "string",
						"description": "结束日期, 格式 YYYY-MM-DD",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "返回数量上限, 默认20",
					},
				},
			},
		},
	}
}

func (t *ListOrdersTool) Execute(ctx context.Context, args json.RawMessage) (*engine.ToolResult, error) {
	var params struct {
		Status    string `json:"status"`
		StartDate string `json:"start_date"`
		EndDate   string `json:"end_date"`
		Limit     int    `json:"limit"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}
	if params.Limit == 0 {
		params.Limit = 20
	}

	// TODO: 调用 order service gRPC
	result := map[string]any{
		"total":  0,
		"orders": []map[string]any{},
	}

	return &engine.ToolResult{
		Success: true,
		Data:    result,
		Source:  "order_service",
	}, nil
}

// ==================== 异常检测工具 ====================

type DetectAbnormalOrdersTool struct{}

func (t *DetectAbnormalOrdersTool) Name() string { return "detect_abnormal_orders" }

func (t *DetectAbnormalOrdersTool) Description() string {
	return "检测异常订单，包括超时未更新物流、疑似丢件、派送异常等。返回异常订单列表及严重程度。"
}

func (t *DetectAbnormalOrdersTool) Schema() map[string]any {
	return map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        "detect_abnormal_orders",
			"description": t.Description(),
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"date_range": map[string]any{
						"type":        "string",
						"description": "日期范围, 如 'today', 'last_3_days', 'last_7_days', '2026-07-18~2026-07-21'",
					},
					"exception_type": map[string]any{
						"type":        "string",
						"description": "异常类型筛选: delay(延迟), lost(丢件), address_error(地址错误), all(全部), 默认all",
					},
				},
			},
		},
	}
}

func (t *DetectAbnormalOrdersTool) Execute(ctx context.Context, args json.RawMessage) (*engine.ToolResult, error) {
	var params struct {
		DateRange     string `json:"date_range"`
		ExceptionType string `json:"exception_type"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	// TODO: 查询 shipment_exception 表
	result := map[string]any{
		"total":           0,
		"abnormal_orders": []map[string]any{},
	}

	return &engine.ToolResult{
		Success: true,
		Data:    result,
		Source:  "exception_service",
	}, nil
}

// ==================== 物流比价工具 ====================

type CompareShippingTool struct{}

func (t *CompareShippingTool) Name() string { return "compare_shipping" }

func (t *CompareShippingTool) Description() string {
	return "对指定订单进行多家物流商的运费和时效比较，返回排序后的方案列表。"
}

func (t *CompareShippingTool) Schema() map[string]any {
	return map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        "compare_shipping",
			"description": t.Description(),
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"order_id": map[string]any{
						"type":        "string",
						"description": "订单ID",
					},
					"weight": map[string]any{
						"type":        "number",
						"description": "包裹重量(kg), 如果不提供则从订单自动获取",
					},
				},
				"required": []string{"order_id"},
			},
		},
	}
}

func (t *CompareShippingTool) Execute(ctx context.Context, args json.RawMessage) (*engine.ToolResult, error) {
	var params struct {
		OrderID string  `json:"order_id"`
		Weight  float64 `json:"weight"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	// TODO: 调用 shipment calculator
	result := map[string]any{
		"order_id": params.OrderID,
		"options": []map[string]any{
			{"provider": "顺丰", "code": "SF", "cost": 23.0, "estimated_days": 1, "score": 95},
			{"provider": "中通", "code": "ZTO", "cost": 12.0, "estimated_days": 2, "score": 85},
			{"provider": "京东", "code": "JD", "cost": 18.0, "estimated_days": 1, "score": 90},
		},
	}

	return &engine.ToolResult{
		Success: true,
		Data:    result,
		Source:  "shipment_service",
	}, nil
}

// ==================== 库存查询工具 ====================

type CheckInventoryTool struct{}

func (t *CheckInventoryTool) Name() string { return "check_inventory" }

func (t *CheckInventoryTool) Description() string {
	return "查询指定SKU的库存信息，包括总库存、可用库存、低库存预警状态。"
}

func (t *CheckInventoryTool) Schema() map[string]any {
	return map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        "check_inventory",
			"description": t.Description(),
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"sku_code": map[string]any{
						"type":        "string",
						"description": "SKU编码",
					},
				},
				"required": []string{"sku_code"},
			},
		},
	}
}

func (t *CheckInventoryTool) Execute(ctx context.Context, args json.RawMessage) (*engine.ToolResult, error) {
	var params struct {
		SkuCode string `json:"sku_code"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	// TODO: 调用 warehouse service gRPC
	result := map[string]any{
		"sku_code":            params.SkuCode,
		"total_stock":         100,
		"available_stock":     85,
		"reserved_stock":      15,
		"is_low_stock":        false,
		"low_stock_threshold": 10,
	}

	return &engine.ToolResult{
		Success: true,
		Data:    result,
		Source:  "warehouse_service",
	}, nil
}

// ==================== 批量发货工具 ====================

type BatchShipTool struct{}

func (t *BatchShipTool) Name() string { return "batch_ship" }

func (t *BatchShipTool) Description() string {
	return "批量发货，为多个订单创建发货单并生成电子面单。返回每个订单的发货结果。"
}

func (t *BatchShipTool) Schema() map[string]any {
	return map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        "batch_ship",
			"description": t.Description(),
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"order_ids": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "订单ID列表",
					},
					"provider_code": map[string]any{
						"type":        "string",
						"description": "物流商编码, 如 SF/ZTO/YTO, 不指定则自动选择最优",
					},
				},
				"required": []string{"order_ids"},
			},
		},
	}
}

func (t *BatchShipTool) Execute(ctx context.Context, args json.RawMessage) (*engine.ToolResult, error) {
	var params struct {
		OrderIDs     []string `json:"order_ids"`
		ProviderCode string   `json:"provider_code"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, fmt.Errorf("参数解析失败: %w", err)
	}

	// TODO: 调用 shipment service + Saga
	result := map[string]any{
		"total":   len(params.OrderIDs),
		"success": 0,
		"failed":  0,
		"results": []map[string]any{},
	}

	return &engine.ToolResult{
		Success: true,
		Data:    result,
		Source:  "shipment_service",
	}, nil
}

// ==================== 工具注册 ====================

// RegisterAllTools 注册所有业务工具
func RegisterAllTools(registry *engine.ToolRegistry) {
	registry.Register(&QueryTrackTool{})
	registry.Register(&QueryOrderTool{})
	registry.Register(&ListOrdersTool{})
	registry.Register(&DetectAbnormalOrdersTool{})
	registry.Register(&CompareShippingTool{})
	registry.Register(&CheckInventoryTool{})
	registry.Register(&BatchShipTool{})
}
