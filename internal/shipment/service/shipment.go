package service

import (
	"context"
	"fmt"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/dao"
	"github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/model"
	"github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/provider"
	"github.com/Books-QAQ/ecommerce-ai-agent/internal/shipment/calculator"
)

type ShipmentService struct {
	shipmentDAO *dao.ShipmentDAO
	providerReg *provider.ProviderRegistry
}

func NewShipmentService(sDAO *dao.ShipmentDAO, reg *provider.ProviderRegistry) *ShipmentService {
	return &ShipmentService{shipmentDAO: sDAO, providerReg: reg}
}

// CreateShipment 创建发货单
func (s *ShipmentService) CreateShipment(ctx context.Context, orderID, shopID uint64, providerCode string, senderAddr, receiverAddr string, shippingFee float64, operator string) (*model.Shipment, error) {
	// 检查是否已发货
	existing, _ := s.shipmentDAO.GetByOrderID(ctx, orderID)
	if existing != nil {
		return nil, fmt.Errorf("该订单已创建发货单")
	}

	p, ok := s.providerReg.Get(providerCode)
	if !ok {
		return nil, fmt.Errorf("物流商 %s 不存在", providerCode)
	}

	shipmentNo := fmt.Sprintf("SHP-%s-%04d", providerCode, orderID%10000)
	shipment := &model.Shipment{
		ShipmentNo:      shipmentNo,
		ShopID:          shopID,
		OrderID:         orderID,
		ProviderCode:    providerCode,
		ProviderName:    p.Name(),
		ShippingFee:     shippingFee,
		SenderAddress:   senderAddr,
		ReceiverAddress: receiverAddr,
		Status:          1,
		Operator:        operator,
	}

	if err := s.shipmentDAO.Create(ctx, shipment); err != nil {
		return nil, fmt.Errorf("创建发货单失败: %w", err)
	}
	return shipment, nil
}

// BatchShip 批量发货
func (s *ShipmentService) BatchShip(ctx context.Context, orderIDs []uint64, shopID uint64, providerCode, senderAddr string, receiverAddrs map[uint64]string, weightFn func(uint64) float64, operator string) ([]*model.Shipment, []error) {
	var results []*model.Shipment
	var errs []error

	for _, orderID := range orderIDs {
		weight := 1.0
		if weightFn != nil {
			weight = weightFn(orderID)
		}

		// 自动选择最优物流商
		code := providerCode
		if code == "" || code == "auto" {
			recs, _ := calculator.Compare(ctx, s.providerReg, senderAddr, receiverAddrs[orderID], weight)
			if len(recs) > 0 {
				code = recs[0].Provider
			} else {
				code = "SF" // fallback
			}
		}

		// 计算运费
		var fee float64
		if p, ok := s.providerReg.Get(code); ok {
			est, err := p.EstimateCost(ctx, senderAddr, receiverAddrs[orderID], weight)
			if err == nil {
				fee = est.Cost
			}
		}

		shipment, err := s.CreateShipment(ctx, orderID, shopID, code, senderAddr, receiverAddrs[orderID], fee, operator)
		if err != nil {
			errs = append(errs, fmt.Errorf("订单%d: %w", orderID, err))
			continue
		}
		results = append(results, shipment)
	}

	return results, errs
}

// CompareShipping 物流比价
func (s *ShipmentService) CompareShipping(ctx context.Context, from, to string, weight float64) ([]calculator.Recommendation, error) {
	return calculator.Compare(ctx, s.providerReg, from, to, weight)
}
