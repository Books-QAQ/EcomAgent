package dao

import (
	"context"
	"fmt"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/model"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// ==================== Warehouse DAO ====================

type WarehouseDAO struct{ db *gorm.DB }

func NewWarehouseDAO(db *gorm.DB) *WarehouseDAO { return &WarehouseDAO{db: db} }

func (d *WarehouseDAO) Create(ctx context.Context, w *model.Warehouse) error {
	return d.db.WithContext(ctx).Create(w).Error
}

func (d *WarehouseDAO) ListByShop(ctx context.Context, shopID uint64) ([]model.Warehouse, error) {
	var list []model.Warehouse
	err := d.db.WithContext(ctx).Where("shop_id = ?", shopID).Find(&list).Error
	return list, err
}

// ==================== Inventory DAO ====================

type InventoryDAO struct {
	db    *gorm.DB
	redis *redis.Client
}

func NewInventoryDAO(db *gorm.DB, rdb *redis.Client) *InventoryDAO {
	return &InventoryDAO{db: db, redis: rdb}
}

func (d *InventoryDAO) GetBySku(ctx context.Context, warehouseID uint64, skuCode string) (*model.Inventory, error) {
	var inv model.Inventory
	err := d.db.WithContext(ctx).Where("warehouse_id = ? AND sku_code = ?", warehouseID, skuCode).First(&inv).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &inv, err
}

func (d *InventoryDAO) List(ctx context.Context, warehouseID uint64) ([]model.Inventory, error) {
	var list []model.Inventory
	err := d.db.WithContext(ctx).Where("warehouse_id = ?", warehouseID).Find(&list).Error
	return list, err
}

func (d *InventoryDAO) ListLowStock(ctx context.Context, warehouseID uint64) ([]model.Inventory, error) {
	var list []model.Inventory
	err := d.db.WithContext(ctx).Where("warehouse_id = ? AND available_stock <= low_stock_threshold", warehouseID).Find(&list).Error
	return list, err
}

// ==================== Redis Lua 库存原子操作 ====================

const availableStockKeyFmt = "stock:%d:%s:available"

// ReserveStock 预占库存 (Redis Lua 原子操作)
func (d *InventoryDAO) ReserveStock(ctx context.Context, warehouseID uint64, skuCode string, qty int, orderNo string) (bool, error) {
	script := `
		local available_key = KEYS[1]
		local reserved_key = KEYS[2]
		local qty = tonumber(ARGV[1])

		local available = tonumber(redis.call('GET', available_key) or '0')
		if available >= qty then
			redis.call('DECRBY', available_key, qty)
			redis.call('INCRBY', reserved_key, qty)
			redis.call('EXPIRE', reserved_key, 86400)
			return 1
		end
		return 0
	`
	availableKey := fmt.Sprintf(availableStockKeyFmt, warehouseID, skuCode)
	reservedKey := fmt.Sprintf("stock:%d:%s:reserved:%s", warehouseID, skuCode, orderNo)

	result, err := d.redis.Eval(ctx, script, []string{availableKey, reservedKey}, qty).Int()
	if err != nil {
		return false, fmt.Errorf("预占库存失败: %w", err)
	}
	return result == 1, nil
}

// ReleaseStock 释放预占库存
func (d *InventoryDAO) ReleaseStock(ctx context.Context, warehouseID uint64, skuCode string, qty int, orderNo string) error {
	script := `
		local available_key = KEYS[1]
		local reserved_key = KEYS[2]
		local qty = tonumber(ARGV[1])

		local reserved = tonumber(redis.call('GET', reserved_key) or '0')
		if reserved > 0 then
			local release = math.min(reserved, qty)
			redis.call('DECRBY', reserved_key, release)
			redis.call('INCRBY', available_key, release)
		end
		return 1
	`
	availableKey := fmt.Sprintf(availableStockKeyFmt, warehouseID, skuCode)
	reservedKey := fmt.Sprintf("stock:%d:%s:reserved:%s", warehouseID, skuCode, orderNo)

	return d.redis.Eval(ctx, script, []string{availableKey, reservedKey}, qty).Err()
}

// DeductStock 确认扣减 (将预占转为实际扣减)
func (d *InventoryDAO) DeductStock(ctx context.Context, warehouseID uint64, skuCode string, qty int, orderNo string) error {
	script := `
		local reserved_key = KEYS[1]
		local qty = tonumber(ARGV[1])

		redis.call('DECRBY', reserved_key, qty)
		if redis.call('GET', reserved_key) == '0' then
			redis.call('DEL', reserved_key)
		end
		return 1
	`
	reservedKey := fmt.Sprintf("stock:%d:%s:reserved:%s", warehouseID, skuCode, orderNo)
	return d.redis.Eval(ctx, script, []string{reservedKey}, qty).Err()
}

// SyncStockToMySQL 将 Redis 库存同步到 MySQL
func (d *InventoryDAO) SyncStockToMySQL(ctx context.Context, warehouseID uint64, skuCode string, available, reserved int) error {
	return d.db.WithContext(ctx).Model(&model.Inventory{}).
		Where("warehouse_id = ? AND sku_code = ?", warehouseID, skuCode).
		Updates(map[string]any{
			"available_stock": gorm.Expr("available_stock + ?", available),
			"reserved_stock":  gorm.Expr("reserved_stock + ?", reserved),
			"total_stock":     gorm.Expr("available_stock + reserved_stock"),
		}).Error
}

// ==================== InventoryLog DAO ====================

type InventoryLogDAO struct{ db *gorm.DB }

func NewInventoryLogDAO(db *gorm.DB) *InventoryLogDAO { return &InventoryLogDAO{db: db} }

func (d *InventoryLogDAO) Create(ctx context.Context, log *model.InventoryLog) error {
	return d.db.WithContext(ctx).Create(log).Error
}

func (d *InventoryLogDAO) List(ctx context.Context, warehouseID uint64, skuCode string, limit int) ([]model.InventoryLog, error) {
	if limit <= 0 {
		limit = 50
	}
	var logs []model.InventoryLog
	err := d.db.WithContext(ctx).Where("warehouse_id = ? AND sku_code = ?", warehouseID, skuCode).
		Order("created_at DESC").Limit(limit).Find(&logs).Error
	return logs, err
}
