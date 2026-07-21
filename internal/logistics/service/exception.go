package service

import (
	"context"
	"fmt"

	exDao "github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/dao"
	"github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/model"
)

type ExceptionService struct {
	exceptionDAO *exDao.ExceptionDAO
	returnDAO    *exDao.ReturnDAO
}

func NewExceptionService(eDAO *exDao.ExceptionDAO, rDAO *exDao.ReturnDAO) *ExceptionService {
	return &ExceptionService{exceptionDAO: eDAO, returnDAO: rDAO}
}

// ==================== 异常管理 ====================

// ListExceptions 异常列表
func (s *ExceptionService) ListExceptions(ctx context.Context, shopID uint64, exType string, status int8, page, size int) ([]model.ShipmentException, int64, error) {
	return s.exceptionDAO.List(ctx, shopID, exType, status, page, size)
}

// GetException 获取异常详情
func (s *ExceptionService) GetException(ctx context.Context, id uint64) (*model.ShipmentException, error) {
	return s.exceptionDAO.GetByID(ctx, id)
}

// ResolveException 处理异常
func (s *ExceptionService) ResolveException(ctx context.Context, id uint64, resolution string) error {
	return s.exceptionDAO.Resolve(ctx, id, resolution)
}

// ==================== 退货管理 ====================

// CreateReturn 创建退货单
func (s *ExceptionService) CreateReturn(ctx context.Context, orderID, shopID uint64, reason string, returnType int8, refundAmount float64) (*model.ReturnOrder, error) {
	returnNo := fmt.Sprintf("RTN-%d-%04d", orderID, shopID%10000)
	r := &model.ReturnOrder{
		ReturnNo:     returnNo,
		OrderID:      orderID,
		ShopID:       shopID,
		Reason:       reason,
		ReturnType:   returnType,
		Status:       1, // 待审核
		RefundAmount: refundAmount,
	}
	if err := s.returnDAO.Create(ctx, r); err != nil {
		return nil, err
	}
	return r, nil
}

// ListReturns 退货列表
func (s *ExceptionService) ListReturns(ctx context.Context, shopID uint64, status int8, page, size int) ([]model.ReturnOrder, int64, error) {
	return s.returnDAO.List(ctx, shopID, status, page, size)
}

// GetReturn 获取退货详情
func (s *ExceptionService) GetReturn(ctx context.Context, id uint64) (*model.ReturnOrder, error) {
	return s.returnDAO.GetByID(ctx, id)
}

// ApproveReturn 审核通过
func (s *ExceptionService) ApproveReturn(ctx context.Context, id uint64, operator string) error {
	return s.returnDAO.UpdateStatus(ctx, id, 1, 2, map[string]any{"operator": operator})
}

// RejectReturn 审核拒绝
func (s *ExceptionService) RejectReturn(ctx context.Context, id uint64, operator string) error {
	return s.returnDAO.UpdateStatus(ctx, id, 1, 3, map[string]any{"operator": operator})
}

// InspectReturn 质检
func (s *ExceptionService) InspectReturn(ctx context.Context, id uint64, result string, operator string) error {
	return s.returnDAO.UpdateStatus(ctx, id, 5, 6, map[string]any{"inspection_result": result, "operator": operator})
}
