package handler

import (
	"net/http"
	"strconv"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/order/dao"
	"github.com/Books-QAQ/ecommerce-ai-agent/internal/order/model"
	"github.com/Books-QAQ/ecommerce-ai-agent/internal/order/service"
	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	orderSvc *service.OrderService
}

func NewOrderHandler(orderSvc *service.OrderService) *OrderHandler {
	return &OrderHandler{orderSvc: orderSvc}
}

// CreateOrder 创建订单
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req service.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	order, err := h.orderSvc.Create(c.Request.Context(), userID.(uint64), &req)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": "创建订单失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": order})
}

// GetOrder 获取订单详情
func (h *OrderHandler) GetOrder(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "message": "订单ID无效"})
		return
	}

	order, err := h.orderSvc.GetOrder(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": "查询订单失败"})
		return
	}
	if order == nil {
		c.JSON(http.StatusOK, gin.H{"code": 2001, "message": "订单不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": order})
}

// ListOrders 订单列表
func (h *OrderHandler) ListOrders(c *gin.Context) {
	shopID, _ := c.Get("shop_id")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	params := dao.ListParams{
		ShopID:   shopID.(uint64),
		Page:     page,
		PageSize: pageSize,
	}

	if statusStr := c.Query("status"); statusStr != "" {
		statusInt, _ := strconv.Atoi(statusStr)
		st := model.OrderStatus(statusInt)
		params.Status = &st
	}
	params.StartDate = c.Query("start_date")
	params.EndDate = c.Query("end_date")

	orders, total, err := h.orderSvc.ListOrders(c.Request.Context(), params)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": "查询订单失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"list":      orders,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// UpdateOrderStatus 更新订单状态
func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "message": "订单ID无效"})
		return
	}

	var req struct {
		Status model.OrderStatus `json:"status" binding:"required"`
		Remark string            `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	operator, _ := c.Get("user_id")
	opName := strconv.FormatUint(operator.(uint64), 10)

	err = h.orderSvc.UpdateStatus(c.Request.Context(), &service.UpdateStatusRequest{
		OrderID:  id,
		ToStatus: req.Status,
		Operator: opName,
		Remark:   req.Remark,
	})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 2003, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success"})
}

// GetOrderLogs 订单操作日志
func (h *OrderHandler) GetOrderLogs(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "message": "订单ID无效"})
		return
	}

	logs, err := h.orderSvc.GetOrderLogs(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": "查询日志失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": logs})
}
