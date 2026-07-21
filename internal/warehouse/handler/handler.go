package handler

import (
	"net/http"
	"strconv"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/warehouse/service"
	"github.com/gin-gonic/gin"
)

type WarehouseHandler struct {
	svc *service.WarehouseService
}

func NewWarehouseHandler(svc *service.WarehouseService) *WarehouseHandler {
	return &WarehouseHandler{svc: svc}
}

// ListInventory 库存列表
func (h *WarehouseHandler) ListInventory(c *gin.Context) {
	whID, _ := strconv.ParseUint(c.DefaultQuery("warehouse_id", "0"), 10, 64)
	list, err := h.svc.ListInventory(c.Request.Context(), whID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

// GetInventory 库存详情
func (h *WarehouseHandler) GetInventory(c *gin.Context) {
	skuCode := c.Param("sku_code")
	whID, _ := strconv.ParseUint(c.DefaultQuery("warehouse_id", "0"), 10, 64)

	// 通过 List 然后过滤; 简化处理
	list, _ := h.svc.ListInventory(c.Request.Context(), whID)
	for _, item := range list {
		if item.SkuCode == skuCode {
			c.JSON(http.StatusOK, gin.H{"code": 0, "data": item})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"code": 4003, "message": "SKU不存在"})
}

// LowStockAlert 低库存预警
func (h *WarehouseHandler) LowStockAlert(c *gin.Context) {
	whID, _ := strconv.ParseUint(c.DefaultQuery("warehouse_id", "0"), 10, 64)
	list, err := h.svc.GetLowStock(c.Request.Context(), whID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}
