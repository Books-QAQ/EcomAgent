package handler

import (
	"net/http"
	"strconv"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/service"
	"github.com/gin-gonic/gin"
)

type LogisticsHandler struct {
	svc *service.LogisticsService
}

func NewLogisticsHandler(svc *service.LogisticsService) *LogisticsHandler {
	return &LogisticsHandler{svc: svc}
}

// QueryTrack 查询物流轨迹
func (h *LogisticsHandler) QueryTrack(c *gin.Context) {
	waybillNo := c.Param("waybill_no")
	info, err := h.svc.QueryTrack(c.Request.Context(), waybillNo)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 3002, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": info})
}

// CreateWaybill 生成电子面单
func (h *LogisticsHandler) CreateWaybill(c *gin.Context) {
	var req struct {
		OrderID      uint64  `json:"order_id" binding:"required"`
		ProviderCode string  `json:"provider_code" binding:"required"`
		SenderAddr   string  `json:"sender_address"`
		ReceiverAddr string  `json:"receiver_address"`
		Weight       float64 `json:"weight"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	wb, err := h.svc.CreateWaybill(c.Request.Context(), req.OrderID, req.ProviderCode, req.SenderAddr, req.ReceiverAddr, req.Weight)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 3003, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": wb})
}

// CancelWaybill 取消电子面单
func (h *LogisticsHandler) CancelWaybill(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.svc.CancelWaybill(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 3003, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success"})
}

// ListShipments 发货单列表
func (h *LogisticsHandler) ListShipments(c *gin.Context) {
	shopID, _ := c.Get("shop_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	list, total, err := h.svc.ListShipments(c.Request.Context(), shopID.(uint64), nil, page, size)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"list": list, "total": total}})
}

// GetShipment 发货单详情
func (h *LogisticsHandler) GetShipment(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	s, err := h.svc.GetShipment(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": s})
}
