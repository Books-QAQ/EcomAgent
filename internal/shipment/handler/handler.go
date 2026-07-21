package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/shipment/service"
	"github.com/gin-gonic/gin"
)

type ShipmentHandler struct {
	svc *service.ShipmentService
}

func NewShipmentHandler(svc *service.ShipmentService) *ShipmentHandler {
	return &ShipmentHandler{svc: svc}
}

// CreateShipment 创建发货单
func (h *ShipmentHandler) CreateShipment(c *gin.Context) {
	var req struct {
		OrderID      uint64  `json:"order_id" binding:"required"`
		ProviderCode string  `json:"provider_code" binding:"required"`
		SenderAddr   string  `json:"sender_address"`
		ReceiverAddr string  `json:"receiver_address"`
		ShippingFee  float64 `json:"shipping_fee"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	shopID, _ := c.Get("shop_id")
	userID, _ := c.Get("user_id")
	op := userID.(uint64)

	s, err := h.svc.CreateShipment(c.Request.Context(), req.OrderID, shopID.(uint64), req.ProviderCode, req.SenderAddr, req.ReceiverAddr, req.ShippingFee, strconv.FormatUint(op, 10))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": s})
}

// BatchShip 批量发货
func (h *ShipmentHandler) BatchShip(c *gin.Context) {
	var req struct {
		OrderIDs      []uint64          `json:"order_ids" binding:"required"`
		ProviderCode  string            `json:"provider_code"`
		SenderAddr    string            `json:"sender_address"`
		ReceiverAddrs map[uint64]string `json:"receiver_addresses"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	shopID, _ := c.Get("shop_id")
	userID, _ := c.Get("user_id")
	op := fmt.Sprintf("user:%d", userID.(uint64))

	results, errs := h.svc.BatchShip(c.Request.Context(), req.OrderIDs, shopID.(uint64), req.ProviderCode, req.SenderAddr, req.ReceiverAddrs, nil, op)

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{"success": len(results), "failed": len(errs), "shipments": results},
	})
}
