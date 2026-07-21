package handler

import (
	"net/http"
	"strconv"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/service"
	"github.com/gin-gonic/gin"
)

type ExceptionHandler struct {
	svc *service.ExceptionService
}

func NewExceptionHandler(svc *service.ExceptionService) *ExceptionHandler {
	return &ExceptionHandler{svc: svc}
}

// ListExceptions 异常列表
func (h *ExceptionHandler) ListExceptions(c *gin.Context) {
	shopID, _ := c.Get("shop_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	exType := c.DefaultQuery("type", "all")
	status, _ := strconv.Atoi(c.DefaultQuery("status", "0"))

	list, total, err := h.svc.ListExceptions(c.Request.Context(), shopID.(uint64), exType, int8(status), page, size)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"list": list, "total": total}})
}

// GetException 异常详情
func (h *ExceptionHandler) GetException(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	ex, err := h.svc.GetException(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": ex})
}

// ResolveException 处理异常
func (h *ExceptionHandler) ResolveException(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Resolution string `json:"resolution"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	if err := h.svc.ResolveException(c.Request.Context(), id, req.Resolution); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success"})
}

// ==================== 退货 ====================

// ListReturns 退货列表
func (h *ExceptionHandler) ListReturns(c *gin.Context) {
	shopID, _ := c.Get("shop_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status, _ := strconv.Atoi(c.DefaultQuery("status", "0"))

	list, total, err := h.svc.ListReturns(c.Request.Context(), shopID.(uint64), int8(status), page, size)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"list": list, "total": total}})
}

// GetReturn 退货详情
func (h *ExceptionHandler) GetReturn(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	r, err := h.svc.GetReturn(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": r})
}

// ApproveReturn 审核通过
func (h *ExceptionHandler) ApproveReturn(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.svc.ApproveReturn(c.Request.Context(), id, "admin"); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success"})
}

// InspectReturn 质检
func (h *ExceptionHandler) InspectReturn(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Result string `json:"result"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	if err := h.svc.InspectReturn(c.Request.Context(), id, req.Result, "admin"); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success"})
}
