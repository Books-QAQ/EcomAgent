package gateway

import (
	"net/http"

	"github.com/Books-QAQ/ecommerce-ai-agent/pkg/auth"

	logH "github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/handler"
	notifyH "github.com/Books-QAQ/ecommerce-ai-agent/internal/notify/handler"
	orderH "github.com/Books-QAQ/ecommerce-ai-agent/internal/order/handler"
	shipH "github.com/Books-QAQ/ecommerce-ai-agent/internal/shipment/handler"
	userH "github.com/Books-QAQ/ecommerce-ai-agent/internal/user/handler"
	whH "github.com/Books-QAQ/ecommerce-ai-agent/internal/warehouse/handler"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes 注册所有路由
func RegisterRoutes(
	r *gin.Engine,
	jwtManager *auth.JWTManager,
	uH *userH.UserHandler,
	oH *orderH.OrderHandler,
	lH *logH.LogisticsHandler,
	shipH *shipH.ShipmentHandler,
	wH *whH.WarehouseHandler,
	exH *logH.ExceptionHandler,
	nH *notifyH.NotifyHandler,
) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "gateway"})
	})

	api := r.Group("/api/v1")
	{
		// ========== Auth (公开) ==========
		auth := api.Group("/auth")
		{
			auth.POST("/register", uH.Register)
			auth.POST("/login", uH.Login)
			auth.POST("/refresh", uH.RefreshToken)
		}

		// 鉴权
		authed := api.Group("")
		authed.Use(JWTAuth(jwtManager))
		{
			// 用户 + 店铺
			authed.GET("/users/me", uH.GetMe)
			authed.PUT("/users/me", uH.UpdateMe)
			authed.POST("/shops", uH.CreateShop)
			authed.GET("/shops", uH.ListShops)

			// 订单
			authed.POST("/orders", oH.CreateOrder)
			authed.GET("/orders", oH.ListOrders)
			authed.GET("/orders/:id", oH.GetOrder)
			authed.PUT("/orders/:id/status", oH.UpdateOrderStatus)
			authed.GET("/orders/:id/logs", oH.GetOrderLogs)

			// 物流
			authed.GET("/logistics/track/:waybill_no", lH.QueryTrack)
			authed.POST("/logistics/waybill", lH.CreateWaybill)
			authed.DELETE("/logistics/waybill/:id", lH.CancelWaybill)

			// 发货
			authed.POST("/shipments", shipH.CreateShipment)
			authed.GET("/shipments", lH.ListShipments)
			authed.GET("/shipments/:id", lH.GetShipment)
			authed.POST("/shipments/batch", shipH.BatchShip)

			// 仓库 + 库存
			authed.GET("/inventory", wH.ListInventory)
			authed.GET("/inventory/:sku_code", wH.GetInventory)
			authed.GET("/inventory/low-stock", wH.LowStockAlert)

			// 异常
			authed.GET("/exceptions", exH.ListExceptions)
			authed.GET("/exceptions/:id", exH.GetException)
			authed.PUT("/exceptions/:id/resolve", exH.ResolveException)

			// 退货
			authed.GET("/returns", exH.ListReturns)
			authed.GET("/returns/:id", exH.GetReturn)
			authed.POST("/returns/:id/approve", exH.ApproveReturn)
			authed.POST("/returns/:id/inspect", exH.InspectReturn)

			// 通知
			authed.GET("/notifications", nH.ListNotifications)
			authed.PUT("/notifications/:id/read", nH.MarkRead)
		}

		// AI Agent (stub)
		agent := api.Group("/agent")
		{
			agent.POST("/chat", stub("Agent 引擎待集成 (Phase 3)"))
		}

		// 分析 + 看板 (stub)
		api.GET("/analytics/dashboard", stub("分析看板待实现 (Phase 4)"))
	}
}

func stub(msg string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"code": 501, "message": msg})
	}
}
