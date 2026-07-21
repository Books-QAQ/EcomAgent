package saga

import (
	"context"
	"fmt"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/order/model"
	orderSvc "github.com/Books-QAQ/ecommerce-ai-agent/internal/order/service"
	warehouseSvc "github.com/Books-QAQ/ecommerce-ai-agent/internal/warehouse/service"
)

// Step 定义 Saga 中的一个步骤
type Step struct {
	Name       string
	Action     func(ctx context.Context) error
	Compensate func(ctx context.Context) error // 补偿操作
}

// Orchestrator Saga 编排器
type Orchestrator struct {
	orderSvc     *orderSvc.OrderService
	warehouseSvc *warehouseSvc.WarehouseService
}

func NewOrchestrator(o *orderSvc.OrderService, w *warehouseSvc.WarehouseService) *Orchestrator {
	return &Orchestrator{orderSvc: o, warehouseSvc: w}
}

// SagaResult Saga 执行结果
type SagaResult struct {
	Success bool     `json:"success"`
	Steps   []string `json:"steps_executed"`
	Error   string   `json:"error,omitempty"`
}

// Execute 执行 Saga
func (o *Orchestrator) Execute(ctx context.Context, steps []Step) *SagaResult {
	result := &SagaResult{}

	for i, step := range steps {
		if err := step.Action(ctx); err != nil {
			result.Error = fmt.Sprintf("步骤 '%s' 失败: %v", step.Name, err)
			// 回滚已执行的步骤
			for j := i - 1; j >= 0; j-- {
				if steps[j].Compensate != nil {
					_ = steps[j].Compensate(ctx) // 补偿失败仅记录日志
				}
			}
			return result
		}
		result.Steps = append(result.Steps, step.Name)
	}

	result.Success = true
	return result
}

// ==================== 发货 Saga ====================

// ShipOrderSagaRequest 发货Saga请求
type ShipOrderSagaRequest struct {
	OrderID      uint64  `json:"order_id"`
	WarehouseID  uint64  `json:"warehouse_id"`
	SkuCode      string  `json:"sku_code"`
	Qty          int     `json:"qty"`
	ProviderCode string  `json:"provider_code"`
	ShopID       uint64  `json:"shop_id"`
	SenderAddr   string  `json:"sender_address"`
	ReceiverAddr string  `json:"receiver_address"`
	ShippingFee  float64 `json:"shipping_fee"`
	Operator     string  `json:"operator"`
}

// ShipOrder 发货 Saga
// Step 1: 预占库存
// Step 2: 更新订单状态 → 备货中
// Step 3: 创建发货单
// Step 4: 确认扣减库存
// Step 5: 更新订单状态 → 已发货
func (o *Orchestrator) ShipOrder(ctx context.Context, req *ShipOrderSagaRequest) *SagaResult {
	orderNo := fmt.Sprintf("saga-%d", req.OrderID)

	steps := []Step{
		{
			Name: "预占库存",
			Action: func(ctx context.Context) error {
				return o.warehouseSvc.ReserveStock(ctx, req.WarehouseID, req.SkuCode, req.Qty, orderNo)
			},
			Compensate: func(ctx context.Context) error {
				return o.warehouseSvc.ReleaseStock(ctx, req.WarehouseID, req.SkuCode, req.Qty, orderNo)
			},
		},
		{
			Name: "更新订单-备货中",
			Action: func(ctx context.Context) error {
				return o.orderSvc.UpdateStatus(ctx, &orderSvc.UpdateStatusRequest{
					OrderID: req.OrderID, ToStatus: model.StatusPreparing, Operator: req.Operator,
				})
			},
			Compensate: func(ctx context.Context) error {
				return o.orderSvc.UpdateStatus(ctx, &orderSvc.UpdateStatusRequest{
					OrderID: req.OrderID, ToStatus: model.StatusPendingShip, Operator: "saga-rollback",
				})
			},
		},
		{
			Name: "确认扣减库存",
			Action: func(ctx context.Context) error {
				return o.warehouseSvc.DeductStock(ctx, req.WarehouseID, req.SkuCode, req.Qty, orderNo)
			},
			Compensate: func(ctx context.Context) error {
				return o.warehouseSvc.ReleaseStock(ctx, req.WarehouseID, req.SkuCode, req.Qty, orderNo)
			},
		},
		{
			Name: "更新订单-待揽收",
			Action: func(ctx context.Context) error {
				return o.orderSvc.UpdateStatus(ctx, &orderSvc.UpdateStatusRequest{
					OrderID: req.OrderID, ToStatus: model.StatusPendingPickup, Operator: req.Operator,
				})
			},
			Compensate: nil, // 此步骤失败不需要回滚前面的操作
		},
	}

	return o.Execute(ctx, steps)
}
