package dao

import (
	"context"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/model"
	"gorm.io/gorm"
)

// ==================== Shipment DAO ====================

type ShipmentDAO struct{ db *gorm.DB }

func NewShipmentDAO(db *gorm.DB) *ShipmentDAO { return &ShipmentDAO{db: db} }

func (d *ShipmentDAO) Create(ctx context.Context, s *model.Shipment) error {
	return d.db.WithContext(ctx).Create(s).Error
}

func (d *ShipmentDAO) GetByID(ctx context.Context, id uint64) (*model.Shipment, error) {
	var s model.Shipment
	err := d.db.WithContext(ctx).First(&s, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &s, err
}

func (d *ShipmentDAO) GetByOrderID(ctx context.Context, orderID uint64) (*model.Shipment, error) {
	var s model.Shipment
	err := d.db.WithContext(ctx).Where("order_id = ?", orderID).First(&s).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &s, err
}

func (d *ShipmentDAO) List(ctx context.Context, shopID uint64, status *int8, page, pageSize int) ([]model.Shipment, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	query := d.db.WithContext(ctx).Model(&model.Shipment{}).Where("shop_id = ?", shopID)
	if status != nil {
		query = query.Where("status = ?", *status)
	}

	var total int64
	query.Count(&total)

	var list []model.Shipment
	err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error
	return list, total, err
}

func (d *ShipmentDAO) UpdateStatus(ctx context.Context, id uint64, status int8) error {
	return d.db.WithContext(ctx).Model(&model.Shipment{}).Where("id = ?", id).Update("status", status).Error
}

// ==================== Waybill DAO ====================

type WaybillDAO struct{ db *gorm.DB }

func NewWaybillDAO(db *gorm.DB) *WaybillDAO { return &WaybillDAO{db: db} }

func (d *WaybillDAO) Create(ctx context.Context, w *model.Waybill) error {
	return d.db.WithContext(ctx).Create(w).Error
}

func (d *WaybillDAO) GetByWaybillNo(ctx context.Context, no string) (*model.Waybill, error) {
	var w model.Waybill
	err := d.db.WithContext(ctx).Where("waybill_no = ?", no).First(&w).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &w, err
}

// ==================== TrackEvent DAO ====================

type TrackEventDAO struct{ db *gorm.DB }

func NewTrackEventDAO(db *gorm.DB) *TrackEventDAO { return &TrackEventDAO{db: db} }

func (d *TrackEventDAO) Create(ctx context.Context, e *model.TrackEvent) error {
	return d.db.WithContext(ctx).Create(e).Error
}

func (d *TrackEventDAO) BatchCreate(ctx context.Context, events []model.TrackEvent) error {
	return d.db.WithContext(ctx).Create(&events).Error
}

func (d *TrackEventDAO) ListByWaybill(ctx context.Context, waybillNo string) ([]model.TrackEvent, error) {
	var events []model.TrackEvent
	err := d.db.WithContext(ctx).Where("waybill_no = ?", waybillNo).Order("event_time ASC").Find(&events).Error
	return events, err
}
