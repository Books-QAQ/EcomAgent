package dao

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/order/model"
	"gorm.io/gorm"
)

type OrderDAO struct{ db *gorm.DB }

func NewOrderDAO(db *gorm.DB) *OrderDAO { return &OrderDAO{db: db} }

// Create 创建订单（含商品项）
func (d *OrderDAO) Create(ctx context.Context, order *model.Order) error {
	return d.db.WithContext(ctx).Create(order).Error
}

// GetByID 获取订单（含商品项）
func (d *OrderDAO) GetByID(ctx context.Context, id uint64) (*model.Order, error) {
	var order model.Order
	err := d.db.WithContext(ctx).Preload("Items").First(&order, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &order, err
}

// GetByOrderNo 根据订单号获取
func (d *OrderDAO) GetByOrderNo(ctx context.Context, orderNo string) (*model.Order, error) {
	var order model.Order
	err := d.db.WithContext(ctx).Preload("Items").Where("order_no = ?", orderNo).First(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &order, err
}

// ListParams 列表查询参数
type ListParams struct {
	ShopID    uint64
	Status    *model.OrderStatus
	StartDate string
	EndDate   string
	Page      int
	PageSize  int
}

// List 订单列表
func (d *OrderDAO) List(ctx context.Context, p ListParams) ([]model.Order, int64, error) {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 || p.PageSize > 100 {
		p.PageSize = 20
	}

	query := d.db.WithContext(ctx).Model(&model.Order{}).Where("shop_id = ?", p.ShopID)

	if p.Status != nil {
		query = query.Where("status = ?", *p.Status)
	}
	if p.StartDate != "" {
		query = query.Where("created_at >= ?", p.StartDate)
	}
	if p.EndDate != "" {
		query = query.Where("created_at <= ?", p.EndDate+" 23:59:59")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var orders []model.Order
	err := query.Order("created_at DESC").
		Offset((p.Page - 1) * p.PageSize).
		Limit(p.PageSize).
		Find(&orders).Error

	return orders, total, err
}

// UpdateStatus 更新订单状态（带合法性校验）
func (d *OrderDAO) UpdateStatus(ctx context.Context, id uint64, fromStatus, toStatus model.OrderStatus) error {
	if !model.CanTransition(fromStatus, toStatus) {
		return fmt.Errorf("非法状态流转: %s → %s", fromStatus.String(), toStatus.String())
	}

	result := d.db.WithContext(ctx).Model(&model.Order{}).
		Where("id = ? AND status = ?", id, fromStatus).
		Update("status", toStatus)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("订单状态已变更，请刷新后重试")
	}
	return nil
}

// ==================== OrderLog ====================

type OrderLogDAO struct{ db *gorm.DB }

func NewOrderLogDAO(db *gorm.DB) *OrderLogDAO { return &OrderLogDAO{db: db} }

func (d *OrderLogDAO) Create(ctx context.Context, log *model.OrderLog) error {
	return d.db.WithContext(ctx).Create(log).Error
}

func (d *OrderLogDAO) ListByOrderID(ctx context.Context, orderID uint64) ([]model.OrderLog, error) {
	var logs []model.OrderLog
	err := d.db.WithContext(ctx).Where("order_id = ?", orderID).
		Order("created_at DESC").Find(&logs).Error
	return logs, err
}

// ==================== helpers ====================

// GenerateOrderNo 生成订单号
func GenerateOrderNo(shopID uint64) string {
	return fmt.Sprintf("ORD-%s-%04d", time.Now().Format("20060102"), shopID%10000)
}
