package model

import (
	"time"

	"gorm.io/gorm"
)

// OrderStatus 订单状态
type OrderStatus int8

const (
	StatusPendingShip   OrderStatus = 1 // 待发货
	StatusPreparing     OrderStatus = 2 // 备货中
	StatusPendingPickup OrderStatus = 3 // 待揽收
	StatusInTransit     OrderStatus = 4 // 运输中
	StatusDelivering    OrderStatus = 5 // 派送中
	StatusSigned        OrderStatus = 6 // 已签收
	StatusCompleted     OrderStatus = 7 // 已完成
	StatusCancelled     OrderStatus = 8 // 已取消
	StatusReturning     OrderStatus = 9 // 退货中
)

func (s OrderStatus) String() string {
	switch s {
	case StatusPendingShip:
		return "待发货"
	case StatusPreparing:
		return "备货中"
	case StatusPendingPickup:
		return "待揽收"
	case StatusInTransit:
		return "运输中"
	case StatusDelivering:
		return "派送中"
	case StatusSigned:
		return "已签收"
	case StatusCompleted:
		return "已完成"
	case StatusCancelled:
		return "已取消"
	case StatusReturning:
		return "退货中"
	default:
		return "未知"
	}
}

// ValidTransitions 合法状态流转
var ValidTransitions = map[OrderStatus][]OrderStatus{
	StatusPendingShip:   {StatusPreparing, StatusCancelled},
	StatusPreparing:     {StatusPendingPickup, StatusCancelled},
	StatusPendingPickup: {StatusInTransit, StatusCancelled},
	StatusInTransit:     {StatusDelivering, StatusReturning},
	StatusDelivering:    {StatusSigned, StatusReturning},
	StatusSigned:        {StatusCompleted, StatusReturning},
	StatusCompleted:     {},
	StatusCancelled:     {},
	StatusReturning:     {StatusCompleted},
}

// CanTransition 检查状态转换是否合法
func CanTransition(from, to OrderStatus) bool {
	for _, allowed := range ValidTransitions[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

// Order 订单
type Order struct {
	ID           uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderNo      string         `gorm:"type:varchar(32);uniqueIndex;not null" json:"order_no"`
	ShopID       uint64         `gorm:"not null;index" json:"shop_id"`
	UserID       uint64         `gorm:"not null" json:"user_id"`
	BuyerName    string         `gorm:"type:varchar(64);not null" json:"buyer_name"`
	BuyerPhone   string         `gorm:"type:varchar(20);not null" json:"buyer_phone"`
	BuyerAddress string         `gorm:"type:json;not null" json:"buyer_address"`
	TotalAmount  float64        `gorm:"type:decimal(10,2);not null" json:"total_amount"`
	Status       OrderStatus    `gorm:"default:1;index" json:"status"`
	Source       int8           `gorm:"default:1;comment:1手动 2AI助手 3批量导入" json:"source"`
	AISessionID  string         `gorm:"type:varchar(64)" json:"ai_session_id"`
	Note         string         `gorm:"type:varchar(512)" json:"note"`
	PaidAt       *time.Time     `json:"paid_at"`
	ShippedAt    *time.Time     `json:"shipped_at"`
	DeliveredAt  *time.Time     `json:"delivered_at"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
	Items        []OrderItem    `gorm:"foreignKey:OrderID" json:"items,omitempty"`
}

func (Order) TableName() string { return "order" }

// OrderItem 订单商品
type OrderItem struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderID     uint64    `gorm:"not null;index" json:"order_id"`
	ProductName string    `gorm:"type:varchar(256);not null" json:"product_name"`
	SkuCode     string    `gorm:"type:varchar(64)" json:"sku_code"`
	Spec        string    `gorm:"type:json" json:"spec"`
	Quantity    int       `gorm:"default:1" json:"quantity"`
	UnitPrice   float64   `gorm:"type:decimal(10,2);not null" json:"unit_price"`
	CreatedAt   time.Time `json:"created_at"`
}

func (OrderItem) TableName() string { return "order_item" }

// OrderLog 订单操作日志
type OrderLog struct {
	ID         uint64       `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderID    uint64       `gorm:"not null;index" json:"order_id"`
	FromStatus *OrderStatus `json:"from_status"`
	ToStatus   OrderStatus  `gorm:"not null" json:"to_status"`
	Operator   string       `gorm:"type:varchar(64);not null" json:"operator"`
	Remark     string       `gorm:"type:varchar(512)" json:"remark"`
	CreatedAt  time.Time    `json:"created_at"`
}

func (OrderLog) TableName() string { return "order_log" }
