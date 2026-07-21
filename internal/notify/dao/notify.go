package dao

import (
	"context"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/notify/model"
	"gorm.io/gorm"
)

type NotifyDAO struct{ db *gorm.DB }

func NewNotifyDAO(db *gorm.DB) *NotifyDAO { return &NotifyDAO{db: db} }

func (d *NotifyDAO) Create(ctx context.Context, n *model.Notification) error {
	return d.db.WithContext(ctx).Create(n).Error
}

func (d *NotifyDAO) List(ctx context.Context, userID uint64, page, pageSize int) ([]model.Notification, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	query := d.db.WithContext(ctx).Model(&model.Notification{}).Where("user_id = ?", userID)
	var total int64
	query.Count(&total)

	var list []model.Notification
	err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error
	return list, total, err
}

func (d *NotifyDAO) MarkRead(ctx context.Context, id uint64) error {
	return d.db.WithContext(ctx).Model(&model.Notification{}).
		Where("id = ?", id).Updates(map[string]any{"status": 1, "read_at": gorm.Expr("NOW()")}).Error
}
