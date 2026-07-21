package dao

import (
	"context"
	"errors"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/user/model"
	"gorm.io/gorm"
)

type UserDAO struct{ db *gorm.DB }

func NewUserDAO(db *gorm.DB) *UserDAO { return &UserDAO{db: db} }

// GetDB 获取DB实例（供上层创建其他DAO）
func (d *UserDAO) GetDB() *gorm.DB { return d.db }

// Create 创建用户
func (d *UserDAO) Create(ctx context.Context, user *model.User) error {
	return d.db.WithContext(ctx).Create(user).Error
}

// GetByID 根据ID获取
func (d *UserDAO) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	var user model.User
	err := d.db.WithContext(ctx).First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

// GetByUsername 根据用户名获取
func (d *UserDAO) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	err := d.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

// GetByPhone 根据手机号获取
func (d *UserDAO) GetByPhone(ctx context.Context, phone string) (*model.User, error) {
	var user model.User
	err := d.db.WithContext(ctx).Where("phone = ?", phone).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

// Update 更新用户
func (d *UserDAO) Update(ctx context.Context, user *model.User) error {
	return d.db.WithContext(ctx).Save(user).Error
}

// UpdateLastLogin 更新最后登录时间
func (d *UserDAO) UpdateLastLogin(ctx context.Context, userID uint64) error {
	return d.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", userID).
		Update("last_login_at", gorm.Expr("NOW()")).Error
}

// ==================== Shop ====================

type ShopDAO struct{ db *gorm.DB }

func NewShopDAO(db *gorm.DB) *ShopDAO { return &ShopDAO{db: db} }

func (d *ShopDAO) Create(ctx context.Context, shop *model.Shop) error {
	return d.db.WithContext(ctx).Create(shop).Error
}

func (d *ShopDAO) GetByUserID(ctx context.Context, userID uint64) ([]model.Shop, error) {
	var shops []model.Shop
	err := d.db.WithContext(ctx).Where("user_id = ?", userID).Find(&shops).Error
	return shops, err
}

func (d *ShopDAO) GetByID(ctx context.Context, id uint64) (*model.Shop, error) {
	var shop model.Shop
	err := d.db.WithContext(ctx).First(&shop, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &shop, err
}
