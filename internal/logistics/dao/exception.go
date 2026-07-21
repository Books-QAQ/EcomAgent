package dao

import (
	"context"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/model"
	"gorm.io/gorm"
)

// ==================== Exception DAO ====================

type ExceptionDAO struct{ db *gorm.DB }

func NewExceptionDAO(db *gorm.DB) *ExceptionDAO { return &ExceptionDAO{db: db} }

func (d *ExceptionDAO) Create(ctx context.Context, e *model.ShipmentException) error {
	return d.db.WithContext(ctx).Create(e).Error
}

func (d *ExceptionDAO) GetByID(ctx context.Context, id uint64) (*model.ShipmentException, error) {
	var e model.ShipmentException
	err := d.db.WithContext(ctx).First(&e, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &e, err
}

func (d *ExceptionDAO) List(ctx context.Context, shopID uint64, exceptionType string, status int8, page, pageSize int) ([]model.ShipmentException, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	query := d.db.WithContext(ctx).Model(&model.ShipmentException{}).
		Joins("JOIN shipment ON shipment.id = shipment_exception.shipment_id").
		Where("shipment.shop_id = ?", shopID)

	if exceptionType != "" && exceptionType != "all" {
		query = query.Where("shipment_exception.exception_type = ?", exceptionType)
	}
	if status > 0 {
		query = query.Where("shipment_exception.status = ?", status)
	}

	var total int64
	query.Count(&total)

	var list []model.ShipmentException
	err := query.Order("shipment_exception.created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error
	return list, total, err
}

func (d *ExceptionDAO) Resolve(ctx context.Context, id uint64, resolution string) error {
	return d.db.WithContext(ctx).Model(&model.ShipmentException{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status": 3, "resolution": resolution, "resolved_at": gorm.Expr("NOW()"),
		}).Error
}

// ==================== Return DAO ====================

type ReturnDAO struct{ db *gorm.DB }

func NewReturnDAO(db *gorm.DB) *ReturnDAO { return &ReturnDAO{db: db} }

func (d *ReturnDAO) Create(ctx context.Context, r *model.ReturnOrder) error {
	return d.db.WithContext(ctx).Create(r).Error
}

func (d *ReturnDAO) GetByID(ctx context.Context, id uint64) (*model.ReturnOrder, error) {
	var r model.ReturnOrder
	err := d.db.WithContext(ctx).First(&r, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &r, err
}

func (d *ReturnDAO) List(ctx context.Context, shopID uint64, status int8, page, pageSize int) ([]model.ReturnOrder, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	query := d.db.WithContext(ctx).Model(&model.ReturnOrder{}).Where("shop_id = ?", shopID)
	if status > 0 {
		query = query.Where("status = ?", status)
	}

	var total int64
	query.Count(&total)

	var list []model.ReturnOrder
	err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error
	return list, total, err
}

// CanTransition 退货状态流转合法性
func CanTransition(from, to int8) bool {
	transitions := map[int8][]int8{
		1: {2, 3, 7}, // 待审核→通过/拒绝/取消
		2: {4, 7},    // 审核通过→待收货/取消
		4: {5, 7},    // 待收货→质检中/取消
		5: {6},       // 质检中→完成
	}
	for _, allowed := range transitions[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

func (d *ReturnDAO) UpdateStatus(ctx context.Context, id uint64, fromStatus, toStatus int8, updates map[string]any) error {
	if !CanTransition(fromStatus, toStatus) {
		return gorm.ErrInvalidData
	}
	updates["status"] = toStatus
	return d.db.WithContext(ctx).Model(&model.ReturnOrder{}).
		Where("id = ? AND status = ?", id, fromStatus).Updates(updates).Error
}
