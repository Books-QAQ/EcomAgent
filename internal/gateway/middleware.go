package gateway

import (
	"net/http"
	"strings"
	"time"

	"github.com/Books-QAQ/ecommerce-ai-agent/pkg/auth"
	"github.com/Books-QAQ/ecommerce-ai-agent/pkg/errs"
	"github.com/Books-QAQ/ecommerce-ai-agent/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CORSMiddleware 跨域中间件
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization,X-Request-ID")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// RequestLogger 请求日志中间件
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		statusCode := c.Writer.Status()

		logger.Info("HTTP Request",
			zap.Int("status", statusCode),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.Duration("latency", latency),
			zap.String("client_ip", c.ClientIP()),
		)
	}
}

// JWTAuth JWT 鉴权中间件
func JWTAuth(jwtManager *auth.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, errs.New(errs.Unauthorized, "缺少Authorization头"))
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, errs.New(errs.Unauthorized, "Authorization格式错误"))
			c.Abort()
			return
		}

		claims, err := jwtManager.Parse(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, errs.New(errs.TokenInvalid, err.Error()))
			c.Abort()
			return
		}

		// 注入用户信息到上下文
		c.Set("user_id", claims.UserID)
		c.Set("shop_id", claims.ShopID)
		c.Set("role", claims.Role)

		c.Next()
	}
}

// RateLimiter 简单限流中间件 (基于Redis)
func RateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: 实现基于 Redis 的滑动窗口限流
		c.Next()
	}
}
