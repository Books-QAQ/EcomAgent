package model

import "time"

// Notification 通知记录
type Notification struct {
	ID        uint64     `gorm:"primaryKey" json:"id"`
	UserID    uint64     `gorm:"index" json:"user_id"`
	Channel   string     `gorm:"type:varchar(32);comment:feishu/email/sms" json:"channel"`
	Title     string     `gorm:"type:varchar(256)" json:"title"`
	Content   string     `gorm:"type:text" json:"content"`
	Status    int8       `gorm:"default:0;comment:0未读 1已读" json:"status"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
}

func (Notification) TableName() string { return "notification" }
