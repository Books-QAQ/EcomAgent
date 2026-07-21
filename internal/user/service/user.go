package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/user/dao"
	"github.com/Books-QAQ/ecommerce-ai-agent/internal/user/model"
	"github.com/Books-QAQ/ecommerce-ai-agent/pkg/auth"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserExists    = errors.New("用户名已存在")
	ErrPhoneExists   = errors.New("手机号已注册")
	ErrUserNotFound  = errors.New("用户不存在")
	ErrPasswordWrong = errors.New("密码错误")
	ErrUserDisabled  = errors.New("账号已被禁用")
)

type UserService struct {
	userDAO    *dao.UserDAO
	jwtManager *auth.JWTManager
}

func NewUserService(userDAO *dao.UserDAO, jwtManager *auth.JWTManager) *UserService {
	return &UserService{userDAO: userDAO, jwtManager: jwtManager}
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Password string `json:"password" binding:"required,min=6,max=128"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
}

// RegisterResponse 注册响应
type RegisterResponse struct {
	UserID uint64 `json:"user_id"`
	Token  string `json:"token"`
}

// Register 用户注册
func (s *UserService) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
	// 检查用户名
	existing, err := s.userDAO.GetByUsername(ctx, req.Username)
	if err != nil {
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}
	if existing != nil {
		return nil, ErrUserExists
	}

	// 检查手机号
	if req.Phone != "" {
		existing, err = s.userDAO.GetByPhone(ctx, req.Phone)
		if err != nil {
			return nil, fmt.Errorf("查询手机号失败: %w", err)
		}
		if existing != nil {
			return nil, ErrPhoneExists
		}
	}

	// 密码哈希
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	user := &model.User{
		Username:     req.Username,
		PasswordHash: string(hash),
		Phone:        req.Phone,
		Email:        req.Email,
		Role:         1,
		Status:       1,
	}

	if err := s.userDAO.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("创建用户失败: %w", err)
	}

	// 签发 JWT（新用户无店铺）
	token, err := s.jwtManager.Generate(user.ID, 0, user.Role)
	if err != nil {
		return nil, fmt.Errorf("生成Token失败: %w", err)
	}

	return &RegisterResponse{UserID: user.ID, Token: token}, nil
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	UserID   uint64 `json:"user_id"`
	Username string `json:"username"`
	Token    string `json:"token"`
	ShopID   uint64 `json:"shop_id"`
}

// Login 用户登录
func (s *UserService) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	user, err := s.userDAO.GetByUsername(ctx, req.Username)
	if err != nil {
		return nil, fmt.Errorf("查询用户失败: %w", err)
	}
	if user == nil {
		// 尝试手机号登录
		user, err = s.userDAO.GetByPhone(ctx, req.Username)
		if err != nil {
			return nil, fmt.Errorf("查询用户失败: %w", err)
		}
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	if user.Status != 1 {
		return nil, ErrUserDisabled
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrPasswordWrong
	}

	// 获取用户店铺（取第一个）
	var shopID uint64
	shops, _ := dao.NewShopDAO(s.userDAO.GetDB()).GetByUserID(ctx, user.ID)
	if len(shops) > 0 {
		shopID = shops[0].ID
	}

	token, err := s.jwtManager.Generate(user.ID, shopID, user.Role)
	if err != nil {
		return nil, fmt.Errorf("生成Token失败: %w", err)
	}

	// 异步更新最后登录时间
	go func() {
		_ = s.userDAO.UpdateLastLogin(context.Background(), user.ID)
	}()

	return &LoginResponse{
		UserID:   user.ID,
		Username: user.Username,
		Token:    token,
		ShopID:   shopID,
	}, nil
}

// GetUser 获取用户信息
func (s *UserService) GetUser(ctx context.Context, userID uint64) (*model.User, error) {
	return s.userDAO.GetByID(ctx, userID)
}

// RefreshToken 刷新Token
func (s *UserService) RefreshToken(ctx context.Context, userID, shopID uint64, role int8) (string, error) {
	return s.jwtManager.Generate(userID, shopID, role)
}

// ==================== Shop Service ====================

type ShopService struct {
	shopDAO *dao.ShopDAO
}

func NewShopService(shopDAO *dao.ShopDAO) *ShopService {
	return &ShopService{shopDAO: shopDAO}
}

type CreateShopRequest struct {
	Name         string `json:"name" binding:"required"`
	ContactName  string `json:"contact_name"`
	ContactPhone string `json:"contact_phone"`
	Address      string `json:"address"`
}

func (s *ShopService) CreateShop(ctx context.Context, userID uint64, req *CreateShopRequest) (*model.Shop, error) {
	shop := &model.Shop{
		UserID:       userID,
		Name:         req.Name,
		ContactName:  req.ContactName,
		ContactPhone: req.ContactPhone,
		Address:      req.Address,
	}
	if err := s.shopDAO.Create(ctx, shop); err != nil {
		return nil, err
	}
	return shop, nil
}

func (s *ShopService) ListShops(ctx context.Context, userID uint64) ([]model.Shop, error) {
	return s.shopDAO.GetByUserID(ctx, userID)
}
