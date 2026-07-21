package service

import (
	"context"
	"fmt"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/notify/dao"
	"github.com/Books-QAQ/ecommerce-ai-agent/internal/notify/model"
	"github.com/Books-QAQ/ecommerce-ai-agent/internal/notify/sender"
)

type NotifyService struct {
	notifyDAO   *dao.NotifyDAO
	multiSender *sender.MultiSender
}

func NewNotifyService(nDAO *dao.NotifyDAO, ms *sender.MultiSender) *NotifyService {
	return &NotifyService{notifyDAO: nDAO, multiSender: ms}
}

// Send 发送通知并记录
func (s *NotifyService) Send(ctx context.Context, userID uint64, channel, title, content string) error {
	msg := &sender.Message{Title: title, Content: content}

	// 异步发送
	go func() {
		to := fmt.Sprintf("user:%d", userID) // 实际应为用户的飞书ID/邮箱
		if err := s.multiSender.Send(context.Background(), channel, to, msg); err != nil {
			// 记录发送失败
		}
	}()

	// 记录通知
	n := &model.Notification{
		UserID:  userID,
		Channel: channel,
		Title:   title,
		Content: content,
		Status:  0,
	}
	return s.notifyDAO.Create(ctx, n)
}

// List 通知列表
func (s *NotifyService) List(ctx context.Context, userID uint64, page, size int) ([]model.Notification, int64, error) {
	return s.notifyDAO.List(ctx, userID, page, size)
}

// MarkRead 标记已读
func (s *NotifyService) MarkRead(ctx context.Context, id uint64) error {
	return s.notifyDAO.MarkRead(ctx, id)
}
