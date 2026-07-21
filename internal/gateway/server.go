package gateway

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Books-QAQ/ecommerce-ai-agent/pkg/auth"
	"github.com/Books-QAQ/ecommerce-ai-agent/pkg/config"
	"github.com/Books-QAQ/ecommerce-ai-agent/pkg/db"
	"github.com/Books-QAQ/ecommerce-ai-agent/pkg/logger"

	logD "github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/dao"
	logH "github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/handler"
	logP "github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/provider"
	logS "github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/service"

	notifyD "github.com/Books-QAQ/ecommerce-ai-agent/internal/notify/dao"
	notifyH "github.com/Books-QAQ/ecommerce-ai-agent/internal/notify/handler"
	notifySender "github.com/Books-QAQ/ecommerce-ai-agent/internal/notify/sender"
	notifyS "github.com/Books-QAQ/ecommerce-ai-agent/internal/notify/service"

	orderD "github.com/Books-QAQ/ecommerce-ai-agent/internal/order/dao"
	orderH "github.com/Books-QAQ/ecommerce-ai-agent/internal/order/handler"
	orderS "github.com/Books-QAQ/ecommerce-ai-agent/internal/order/service"

	shipH "github.com/Books-QAQ/ecommerce-ai-agent/internal/shipment/handler"
	shipS "github.com/Books-QAQ/ecommerce-ai-agent/internal/shipment/service"

	userD "github.com/Books-QAQ/ecommerce-ai-agent/internal/user/dao"
	userH "github.com/Books-QAQ/ecommerce-ai-agent/internal/user/handler"
	userS "github.com/Books-QAQ/ecommerce-ai-agent/internal/user/service"

	whDao "github.com/Books-QAQ/ecommerce-ai-agent/internal/warehouse/dao"
	whH "github.com/Books-QAQ/ecommerce-ai-agent/internal/warehouse/handler"
	whS "github.com/Books-QAQ/ecommerce-ai-agent/internal/warehouse/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Run 启动网关服务
func Run(cfgPath string) {
	cfg, err := config.Load(cfgPath)
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	logger.Init(cfg.App.Env)
	defer logger.Sync()

	logger.Info("Starting Gateway",
		zap.String("app", cfg.App.Name),
		zap.String("env", cfg.App.Env),
		zap.Int("port", cfg.App.Port),
	)

	if err := db.InitMySQL(cfg.MySQL); err != nil {
		logger.Fatal("Failed to connect MySQL", zap.Error(err))
	}
	if err := db.InitRedis(cfg.Redis); err != nil {
		logger.Fatal("Failed to connect Redis", zap.Error(err))
	}
	defer db.Close()

	// ========== DI: JWT ==========
	jwtManager := auth.NewJWTManager(cfg.JWT.Secret, cfg.JWT.ExpireHour)

	// ========== DI: User ==========
	uDAO := userD.NewUserDAO(db.DB)
	sDAO := userD.NewShopDAO(db.DB)
	uSvc := userS.NewUserService(uDAO, jwtManager)
	sSvc := userS.NewShopService(sDAO)
	uH := userH.NewUserHandler(uSvc, sSvc)

	// ========== DI: Order ==========
	oDAO := orderD.NewOrderDAO(db.DB)
	olDAO := orderD.NewOrderLogDAO(db.DB)
	oSvc := orderS.NewOrderService(oDAO, olDAO)
	oH := orderH.NewOrderHandler(oSvc)

	// ========== DI: Logistics ==========
	providerReg := logP.NewProviderRegistry()
	providerReg.Register(logP.NewMockProvider("SF", "顺丰速运", 18.0, 3.5, 1))
	providerReg.Register(logP.NewMockProvider("ZTO", "中通快递", 8.0, 2.0, 2))
	providerReg.Register(logP.NewMockProvider("YTO", "圆通速递", 10.0, 2.5, 2))
	providerReg.Register(logP.NewMockProvider("JD", "京东物流", 16.0, 3.0, 1))

	shDAO := logD.NewShipmentDAO(db.DB)
	wbDAO := logD.NewWaybillDAO(db.DB)
	tkDAO := logD.NewTrackEventDAO(db.DB)
	lSvc := logS.NewLogisticsService(shDAO, wbDAO, tkDAO, providerReg)
	lH := logH.NewLogisticsHandler(lSvc)

	// ========== DI: Shipment ==========
	shipSvc := shipS.NewShipmentService(shDAO, providerReg)
	shipH := shipH.NewShipmentHandler(shipSvc)

	// ========== DI: Warehouse ==========
	whD := whDao.NewWarehouseDAO(db.DB)
	invD := whDao.NewInventoryDAO(db.DB, db.Redis)
	ilD := whDao.NewInventoryLogDAO(db.DB)
	wSvc := whS.NewWarehouseService(whD, invD, ilD)
	wH := whH.NewWarehouseHandler(wSvc)

	// ========== DI: Exception + Return ==========
	exD := logD.NewExceptionDAO(db.DB)
	rtD := logD.NewReturnDAO(db.DB)
	exSvc := logS.NewExceptionService(exD, rtD)
	exH := logH.NewExceptionHandler(exSvc)

	// ========== DI: Notify ==========
	multiSender := notifySender.NewMultiSender()
	multiSender.Register(notifySender.NewFeishuSender(""))
	nDAO := notifyD.NewNotifyDAO(db.DB)
	nSvc := notifyS.NewNotifyService(nDAO, multiSender)
	nH := notifyH.NewNotifyHandler(nSvc)

	// ========== Gin ==========
	gin.SetMode(gin.ReleaseMode)
	if cfg.App.Env == "dev" {
		gin.SetMode(gin.DebugMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(CORSMiddleware())
	r.Use(RequestLogger())

	RegisterRoutes(r, jwtManager, uH, oH, lH, shipH, wH, exH, nH)

	// ========== Start ==========
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.App.Port),
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	logger.Info("Gateway is running", zap.String("addr", srv.Addr))

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", zap.Error(err))
	}
	logger.Info("Server exited")
}
