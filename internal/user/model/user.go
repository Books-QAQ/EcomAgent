package model

import (
	"time"

	"gorm.io/gorm"
)

// User 用户/商家
type User struct {
	ID           uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	Username     string         `gorm:"type:varchar(64);uniqueIndex;not null" json:"username"`
	PasswordHash string         `gorm:"type:varchar(255);not null" json:"-"`
	Phone        string         `gorm:"type:varchar(20);index" json:"phone"`
	Email        string         `gorm:"type:varchar(128);index" json:"email"`
	Avatar       string         `gorm:"type:varchar(512)" json:"avatar"`
	Role         int8           `gorm:"default:1;comment:1商家 2管理员" json:"role"`
	Status       int8           `gorm:"default:1;comment:1正常 2禁用" json:"status"`
	LastLoginAt  *time.Time     `json:"last_login_at"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (User) TableName() string { return "user" }

// Shop 店铺
type Shop struct {
	ID           uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       uint64         `gorm:"not null;index" json:"user_id"`
	Name         string         `gorm:"type:varchar(128);not null" json:"name"`
	Logo         string         `gorm:"type:varchar(512)" json:"logo"`
	ContactName  string         `gorm:"type:varchar(64)" json:"contact_name"`
	ContactPhone string         `gorm:"type:varchar(20)" json:"contact_phone"`
	Address      string         `gorm:"type:json" json:"address"`
	Status       int8           `gorm:"default:1" json:"status"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Shop) TableName() string { return "shop" }
