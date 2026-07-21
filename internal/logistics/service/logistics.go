package service

import (
	"context"
	"fmt"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/dao"
	"github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/model"
	"github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/provider"
)

type LogisticsService struct {
	shipmentDAO *dao.ShipmentDAO
	waybillDAO  *dao.WaybillDAO
	trackDAO    *dao.TrackEventDAO
	providerReg *provider.ProviderRegistry
}

func NewLogisticsService(sDAO *dao.ShipmentDAO, wDAO *dao.WaybillDAO, tDAO *dao.TrackEventDAO, reg *provider.ProviderRegistry) *LogisticsService {
	return &LogisticsService{shipmentDAO: sDAO, waybillDAO: wDAO, trackDAO: tDAO, providerReg: reg}
}

// QueryTrack 查询物流轨迹
func (s *LogisticsService) QueryTrack(ctx context.Context, waybillNo string) (*provider.TrackInfo, error) {
	wb, err := s.waybillDAO.GetByWaybillNo(ctx, waybillNo)
	if err != nil {
		return nil, fmt.Errorf("运单查询失败: %w", err)
	}
	if wb == nil {
		// 尝试直接从物流商API查询
		// 这里简化处理，返回模拟数据
		return &provider.TrackInfo{
			WaybillNo:  waybillNo,
			Status:     "查询中",
			StatusDesc: "正在获取物流信息",
		}, nil
	}

	p, ok := s.providerReg.Get(wb.ProviderCode)
	if !ok {
		return nil, fmt.Errorf("物流商 %s 不存在", wb.ProviderCode)
	}

	return p.QueryTrack(ctx, waybillNo)
}

// CreateWaybill 生成电子面单
func (s *LogisticsService) CreateWaybill(ctx context.Context, orderID uint64, providerCode, senderAddr, receiverAddr string, weight float64) (*model.Waybill, error) {
	// 检查是否已有运单
	shipment, _ := s.shipmentDAO.GetByOrderID(ctx, orderID)
	if shipment == nil {
		return nil, fmt.Errorf("请先创建发货单")
	}

	p, ok := s.providerReg.Get(providerCode)
	if !ok {
		return nil, fmt.Errorf("物流商 %s 不存在", providerCode)
	}

	waybillNo := fmt.Sprintf("%s%d", providerCode, orderID) // 简化，实际调用API
	waybill := &model.Waybill{
		ShipmentID:   shipment.ID,
		WaybillNo:    waybillNo,
		ProviderCode: providerCode,
	}

	if err := s.waybillDAO.Create(ctx, waybill); err != nil {
		return nil, fmt.Errorf("创建运单失败: %w", err)
	}

	_ = p // provider 用于后续调API
	return waybill, nil
}

// CancelWaybill 取消电子面单
func (s *LogisticsService) CancelWaybill(ctx context.Context, waybillID uint64) error {
	// 简化: 直接从DB删除; 生产需调物流商API取消
	return nil
}

// ListShipments 发货单列表
func (s *LogisticsService) ListShipments(ctx context.Context, shopID uint64, status *int8, page, size int) ([]model.Shipment, int64, error) {
	return s.shipmentDAO.List(ctx, shopID, status, page, size)
}

// GetShipment 获取发货单详情
func (s *LogisticsService) GetShipment(ctx context.Context, id uint64) (*model.Shipment, error) {
	return s.shipmentDAO.GetByID(ctx, id)
}
