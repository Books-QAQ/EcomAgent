package sender

import (
	"context"
	"fmt"
)

// Message 通知消息
type Message struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

// Sender 发送器接口
type Sender interface {
	Channel() string
	Send(ctx context.Context, to string, msg *Message) error
}

// ==================== 飞书发送器 ====================

type FeishuSender struct {
	WebhookURL string
}

func NewFeishuSender(webhookURL string) *FeishuSender {
	return &FeishuSender{WebhookURL: webhookURL}
}

func (s *FeishuSender) Channel() string { return "feishu" }

func (s *FeishuSender) Send(ctx context.Context, to string, msg *Message) error {
	if s.WebhookURL == "" {
		return nil // 静默跳过（未配置webhook）
	}
	// TODO: 实际HTTP调用飞书webhook
	_ = ctx
	_ = to
	return nil
}

// ==================== 邮件发送器 ====================

type EmailSender struct {
	SMTPHost string
	SMTPPort int
	From     string
	Password string
}

func NewEmailSender(host string, port int, from, password string) *EmailSender {
	return &EmailSender{SMTPHost: host, SMTPPort: port, From: from, Password: password}
}

func (s *EmailSender) Channel() string { return "email" }

func (s *EmailSender) Send(ctx context.Context, to string, msg *Message) error {
	// TODO: 实际SMTP发送
	return nil
}

// ==================== 多路发送器 ====================

type MultiSender struct {
	senders map[string]Sender
}

func NewMultiSender() *MultiSender {
	return &MultiSender{senders: make(map[string]Sender)}
}

func (m *MultiSender) Register(s Sender) {
	m.senders[s.Channel()] = s
}

func (m *MultiSender) Send(ctx context.Context, channel, to string, msg *Message) error {
	s, ok := m.senders[channel]
	if !ok {
		return fmt.Errorf("不支持的发送渠道: %s", channel)
	}
	return s.Send(ctx, to, msg)
}

func (m *MultiSender) SendAll(ctx context.Context, to string, msg *Message) []error {
	var errs []error
	for _, s := range m.senders {
		if err := s.Send(ctx, to, msg); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}
