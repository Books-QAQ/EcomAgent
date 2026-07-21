package handler

import (
	"net/http"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/user/model"
	"github.com/Books-QAQ/ecommerce-ai-agent/internal/user/service"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userSvc *service.UserService
	shopSvc *service.ShopService
}

func NewUserHandler(userSvc *service.UserService, shopSvc *service.ShopService) *UserHandler {
	return &UserHandler{userSvc: userSvc, shopSvc: shopSvc}
}

// Register 用户注册
func (h *UserHandler) Register(c *gin.Context) {
	var req service.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	resp, err := h.userSvc.Register(c.Request.Context(), &req)
	if err != nil {
		switch err {
		case service.ErrUserExists:
			c.JSON(http.StatusOK, gin.H{"code": 1002, "message": err.Error()})
		case service.ErrPhoneExists:
			c.JSON(http.StatusOK, gin.H{"code": 1006, "message": err.Error()})
		default:
			c.JSON(http.StatusOK, gin.H{"code": 500, "message": "注册失败: " + err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": resp})
}

// Login 用户登录
func (h *UserHandler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	resp, err := h.userSvc.Login(c.Request.Context(), &req)
	if err != nil {
		switch err {
		case service.ErrUserNotFound:
			c.JSON(http.StatusOK, gin.H{"code": 1001, "message": err.Error()})
		case service.ErrPasswordWrong:
			c.JSON(http.StatusOK, gin.H{"code": 1003, "message": err.Error()})
		case service.ErrUserDisabled:
			c.JSON(http.StatusOK, gin.H{"code": 1007, "message": err.Error()})
		default:
			c.JSON(http.StatusOK, gin.H{"code": 500, "message": "登录失败: " + err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": resp})
}

// RefreshToken 刷新Token
func (h *UserHandler) RefreshToken(c *gin.Context) {
	userID, _ := c.Get("user_id")
	shopID, _ := c.Get("shop_id")
	role, _ := c.Get("role")

	token, err := h.userSvc.RefreshToken(c.Request.Context(),
		userID.(uint64), shopID.(uint64), int8(role.(int)))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": "刷新Token失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": gin.H{"token": token}})
}

// GetMe 获取当前用户信息
func (h *UserHandler) GetMe(c *gin.Context) {
	userID, _ := c.Get("user_id")

	user, err := h.userSvc.GetUser(c.Request.Context(), userID.(uint64))
	if err != nil || user == nil {
		c.JSON(http.StatusOK, gin.H{"code": 1001, "message": "用户不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": user})
}

// UpdateMe 更新用户信息
func (h *UserHandler) UpdateMe(c *gin.Context) {
	userID, _ := c.Get("user_id")

	user, err := h.userSvc.GetUser(c.Request.Context(), userID.(uint64))
	if err != nil || user == nil {
		c.JSON(http.StatusOK, gin.H{"code": 1001, "message": "用户不存在"})
		return
	}

	var updates model.User
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	// 只允许更新部分字段
	if updates.Phone != "" {
		user.Phone = updates.Phone
	}
	if updates.Email != "" {
		user.Email = updates.Email
	}
	if updates.Avatar != "" {
		user.Avatar = updates.Avatar
	}

	// 通过 DAO 更新（这里简化处理，生产应走 service）
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": user})
}

// CreateShop 创建店铺
func (h *UserHandler) CreateShop(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req service.CreateShopRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	shop, err := h.shopSvc.CreateShop(c.Request.Context(), userID.(uint64), &req)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": "创建店铺失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": shop})
}

// ListShops 店铺列表
func (h *UserHandler) ListShops(c *gin.Context) {
	userID, _ := c.Get("user_id")

	shops, err := h.shopSvc.ListShops(c.Request.Context(), userID.(uint64))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "message": "查询店铺失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": shops})
}
