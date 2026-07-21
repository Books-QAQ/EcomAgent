package model

import "time"

// Shipment 发货单
type Shipment struct {
	ID              uint64    `gorm:"primaryKey" json:"id"`
	ShipmentNo      string    `gorm:"type:varchar(32);uniqueIndex" json:"shipment_no"`
	ShopID          uint64    `gorm:"index" json:"shop_id"`
	OrderID         uint64    `gorm:"uniqueIndex" json:"order_id"`
	ProviderCode    string    `gorm:"type:varchar(32)" json:"provider_code"`
	ProviderName    string    `gorm:"type:varchar(64)" json:"provider_name"`
	ShippingFee     float64   `gorm:"type:decimal(10,2)" json:"shipping_fee"`
	SenderAddress   string    `gorm:"type:json" json:"sender_address"`
	ReceiverAddress string    `gorm:"type:json" json:"receiver_address"`
	Status          int8      `gorm:"default:1;comment:1待揽收 2已揽收 3运输中 4派送中 5已签收 6异常" json:"status"`
	Operator        string    `gorm:"type:varchar(64)" json:"operator"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (Shipment) TableName() string { return "shipment" }

// Waybill 运单
type Waybill struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	ShipmentID   uint64    `gorm:"index" json:"shipment_id"`
	WaybillNo    string    `gorm:"type:varchar(64);uniqueIndex" json:"waybill_no"`
	ProviderCode string    `gorm:"type:varchar(32)" json:"provider_code"`
	EWaybillData string    `gorm:"type:json" json:"e_waybill_data"`
	PrintStatus  int8      `gorm:"default:0" json:"print_status"`
	CreatedAt    time.Time `json:"created_at"`
}

func (Waybill) TableName() string { return "waybill" }

// TrackEvent 物流轨迹事件
type TrackEvent struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	WaybillNo  string    `gorm:"type:varchar(64);index" json:"waybill_no"`
	Status     string    `gorm:"type:varchar(32)" json:"status"`
	StatusDesc string    `gorm:"type:varchar(256)" json:"status_desc"`
	Location   string    `gorm:"type:varchar(256)" json:"location"`
	EventTime  time.Time `json:"event_time"`
	RawData    string    `gorm:"type:json" json:"raw_data"`
	CreatedAt  time.Time `json:"created_at"`
}

func (TrackEvent) TableName() string { return "track_event" }

// ShipmentException 物流异常
type ShipmentException struct {
	ID            uint64     `gorm:"primaryKey" json:"id"`
	ShipmentID    uint64     `gorm:"index" json:"shipment_id"`
	WaybillNo     string     `gorm:"type:varchar(64)" json:"waybill_no"`
	ExceptionType string     `gorm:"type:varchar(32);comment:DELAY/LOST/DAMAGED/REJECTED/ADDRESS_ERROR" json:"exception_type"`
	ExceptionDesc string     `gorm:"type:varchar(512)" json:"exception_desc"`
	Severity      int8       `gorm:"default:1;comment:1低 2中 3高 4紧急" json:"severity"`
	Status        int8       `gorm:"default:1;comment:1待处理 2处理中 3已解决 4已关闭" json:"status"`
	Resolution    string     `gorm:"type:varchar(512)" json:"resolution"`
	ResolvedAt    *time.Time `json:"resolved_at"`
	DetectedBy    string     `gorm:"type:varchar(32);comment:SYSTEM/AI/MANUAL" json:"detected_by"`
	CreatedAt     time.Time  `json:"created_at"`
}

func (ShipmentException) TableName() string { return "shipment_exception" }

// ReturnOrder 退货单
type ReturnOrder struct {
	ID               uint64    `gorm:"primaryKey" json:"id"`
	ReturnNo         string    `gorm:"type:varchar(32);uniqueIndex" json:"return_no"`
	OrderID          uint64    `gorm:"index" json:"order_id"`
	ShopID           uint64    `gorm:"index" json:"shop_id"`
	Reason           string    `gorm:"type:varchar(512)" json:"reason"`
	ReturnType       int8      `gorm:"comment:1退货退款 2仅退款 3换货" json:"return_type"`
	Status           int8      `gorm:"default:1;comment:1待审核 2通过 3拒绝 4待收货 5质检中 6完成 7取消" json:"status"`
	RefundAmount     float64   `gorm:"type:decimal(10,2)" json:"refund_amount"`
	InspectionResult string    `gorm:"type:varchar(512)" json:"inspection_result"`
	Operator         string    `gorm:"type:varchar(64)" json:"operator"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (ReturnOrder) TableName() string { return "return_order" }

// Inventory 库存
type Inventory struct {
	ID                uint64    `gorm:"primaryKey" json:"id"`
	WarehouseID       uint64    `gorm:"uniqueIndex:idx_warehouse_sku" json:"warehouse_id"`
	SkuCode           string    `gorm:"type:varchar(64);uniqueIndex:idx_warehouse_sku" json:"sku_code"`
	ProductName       string    `gorm:"type:varchar(256)" json:"product_name"`
	TotalStock        int       `json:"total_stock"`
	AvailableStock    int       `json:"available_stock"`
	ReservedStock     int       `json:"reserved_stock"`
	LowStockThreshold int       `gorm:"default:10" json:"low_stock_threshold"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (Inventory) TableName() string { return "inventory" }

// InventoryLog 库存流水
type InventoryLog struct {
	ID          uint64    `gorm:"primaryKey" json:"id"`
	WarehouseID uint64    `gorm:"index:idx_wh_sku" json:"warehouse_id"`
	SkuCode     string    `gorm:"type:varchar(64);index:idx_wh_sku" json:"sku_code"`
	ChangeType  string    `gorm:"type:varchar(32)" json:"change_type"`
	ChangeQty   int       `json:"change_qty"`
	AfterQty    int       `json:"after_qty"`
	RefOrderNo  string    `gorm:"type:varchar(64)" json:"ref_order_no"`
	Operator    string    `gorm:"type:varchar(64)" json:"operator"`
	CreatedAt   time.Time `gorm:"index" json:"created_at"`
}

func (InventoryLog) TableName() string { return "inventory_log" }

// Warehouse 仓库
type Warehouse struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	ShopID    uint64    `gorm:"index" json:"shop_id"`
	Name      string    `gorm:"type:varchar(128)" json:"name"`
	Address   string    `gorm:"type:json" json:"address"`
	Status    int8      `gorm:"default:1" json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func (Warehouse) TableName() string { return "warehouse" }
