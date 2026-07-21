package service

import (
	"context"
	"fmt"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/model"
	warehouseDao "github.com/Books-QAQ/ecommerce-ai-agent/internal/warehouse/dao"
)

type WarehouseService struct {
	warehouseDAO *warehouseDao.WarehouseDAO
	inventoryDAO *warehouseDao.InventoryDAO
	invLogDAO    *warehouseDao.InventoryLogDAO
}

func NewWarehouseService(wDAO *warehouseDao.WarehouseDAO, iDAO *warehouseDao.InventoryDAO, lDAO *warehouseDao.InventoryLogDAO) *WarehouseService {
	return &WarehouseService{warehouseDAO: wDAO, inventoryDAO: iDAO, invLogDAO: lDAO}
}

// ReserveStock 预占库存
func (s *WarehouseService) ReserveStock(ctx context.Context, warehouseID uint64, skuCode string, qty int, orderNo string) error {
	ok, err := s.inventoryDAO.ReserveStock(ctx, warehouseID, skuCode, qty, orderNo)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("库存不足: %s 可用库存不够 %d", skuCode, qty)
	}

	s.invLogDAO.Create(ctx, &model.InventoryLog{
		WarehouseID: warehouseID, SkuCode: skuCode, ChangeType: "RESERVE",
		ChangeQty: -qty, AfterQty: 0, RefOrderNo: orderNo, Operator: "system",
	})
	return nil
}

// DeductStock 确认扣减
func (s *WarehouseService) DeductStock(ctx context.Context, warehouseID uint64, skuCode string, qty int, orderNo string) error {
	if err := s.inventoryDAO.DeductStock(ctx, warehouseID, skuCode, qty, orderNo); err != nil {
		return err
	}

	s.invLogDAO.Create(ctx, &model.InventoryLog{
		WarehouseID: warehouseID, SkuCode: skuCode, ChangeType: "OUT",
		ChangeQty: -qty, AfterQty: 0, RefOrderNo: orderNo, Operator: "system",
	})
	return nil
}

// ReleaseStock 释放库存
func (s *WarehouseService) ReleaseStock(ctx context.Context, warehouseID uint64, skuCode string, qty int, orderNo string) error {
	return s.inventoryDAO.ReleaseStock(ctx, warehouseID, skuCode, qty, orderNo)
}

// ListInventory 库存列表
func (s *WarehouseService) ListInventory(ctx context.Context, warehouseID uint64) ([]model.Inventory, error) {
	return s.inventoryDAO.List(ctx, warehouseID)
}

// GetLowStock 低库存预警
func (s *WarehouseService) GetLowStock(ctx context.Context, warehouseID uint64) ([]model.Inventory, error) {
	return s.inventoryDAO.ListLowStock(ctx, warehouseID)
}

// ListWarehouses 仓库列表
func (s *WarehouseService) ListWarehouses(ctx context.Context, shopID uint64) ([]model.Warehouse, error) {
	return s.warehouseDAO.ListByShop(ctx, shopID)
}
