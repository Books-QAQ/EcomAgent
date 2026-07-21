package service

import (
	"context"
	"fmt"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/order/dao"
	"github.com/Books-QAQ/ecommerce-ai-agent/internal/order/model"
)

type OrderService struct {
	orderDAO    *dao.OrderDAO
	orderLogDAO *dao.OrderLogDAO
}

func NewOrderService(orderDAO *dao.OrderDAO, orderLogDAO *dao.OrderLogDAO) *OrderService {
	return &OrderService{orderDAO: orderDAO, orderLogDAO: orderLogDAO}
}

// CreateOrderRequest 创建订单请求
type CreateOrderRequest struct {
	ShopID       uint64                   `json:"shop_id"`
	BuyerName    string                   `json:"buyer_name" binding:"required"`
	BuyerPhone   string                   `json:"buyer_phone" binding:"required"`
	BuyerAddress string                   `json:"buyer_address" binding:"required"`
	Items        []CreateOrderItemRequest `json:"items" binding:"required,min=1"`
	Note         string                   `json:"note"`
	Source       int8                     `json:"source"`
}

type CreateOrderItemRequest struct {
	ProductName string  `json:"product_name" binding:"required"`
	SkuCode     string  `json:"sku_code"`
	Spec        string  `json:"spec"`
	Quantity    int     `json:"quantity" binding:"required,min=1"`
	UnitPrice   float64 `json:"unit_price" binding:"required,min=0"`
}

// Create 创建订单
func (s *OrderService) Create(ctx context.Context, userID uint64, req *CreateOrderRequest) (*model.Order, error) {
	if req.Source == 0 {
		req.Source = 1 // 手动创建
	}

	var totalAmount float64
	items := make([]model.OrderItem, len(req.Items))
	for i, item := range req.Items {
		items[i] = model.OrderItem{
			ProductName: item.ProductName,
			SkuCode:     item.SkuCode,
			Spec:        item.Spec,
			Quantity:    item.Quantity,
			UnitPrice:   item.UnitPrice,
		}
		totalAmount += float64(item.Quantity) * item.UnitPrice
	}

	order := &model.Order{
		OrderNo:      dao.GenerateOrderNo(req.ShopID),
		ShopID:       req.ShopID,
		UserID:       userID,
		BuyerName:    req.BuyerName,
		BuyerPhone:   req.BuyerPhone,
		BuyerAddress: req.BuyerAddress,
		TotalAmount:  totalAmount,
		Status:       model.StatusPendingShip,
		Source:       req.Source,
		Note:         req.Note,
		Items:        items,
	}

	if err := s.orderDAO.Create(ctx, order); err != nil {
		return nil, fmt.Errorf("创建订单失败: %w", err)
	}

	// 记录操作日志
	s.orderLogDAO.Create(ctx, &model.OrderLog{
		OrderID:  order.ID,
		ToStatus: model.StatusPendingShip,
		Operator: "system",
		Remark:   "创建订单",
	})

	return order, nil
}

// GetOrder 获取订单详情
func (s *OrderService) GetOrder(ctx context.Context, orderID uint64) (*model.Order, error) {
	return s.orderDAO.GetByID(ctx, orderID)
}

// ListOrders 订单列表
func (s *OrderService) ListOrders(ctx context.Context, p dao.ListParams) ([]model.Order, int64, error) {
	return s.orderDAO.List(ctx, p)
}

// UpdateStatusRequest 状态变更请求
type UpdateStatusRequest struct {
	OrderID  uint64            `json:"order_id"`
	ToStatus model.OrderStatus `json:"to_status"`
	Operator string            `json:"operator"`
	Remark   string            `json:"remark"`
}

// UpdateStatus 更新订单状态
func (s *OrderService) UpdateStatus(ctx context.Context, req *UpdateStatusRequest) error {
	order, err := s.orderDAO.GetByID(ctx, req.OrderID)
	if err != nil {
		return fmt.Errorf("查询订单失败: %w", err)
	}
	if order == nil {
		return fmt.Errorf("订单不存在")
	}

	if err := s.orderDAO.UpdateStatus(ctx, req.OrderID, order.Status, req.ToStatus); err != nil {
		return err
	}

	// 记录日志
	return s.orderLogDAO.Create(ctx, &model.OrderLog{
		OrderID:    req.OrderID,
		FromStatus: &order.Status,
		ToStatus:   req.ToStatus,
		Operator:   req.Operator,
		Remark:     req.Remark,
	})
}

// GetOrderLogs 获取订单操作日志
func (s *OrderService) GetOrderLogs(ctx context.Context, orderID uint64) ([]model.OrderLog, error) {
	return s.orderLogDAO.ListByOrderID(ctx, orderID)
}
