package service

import (
	"context"
	"log"

	"github.com/sms-store/internal/model"
	"github.com/sms-store/internal/repository"
)

type SmsService interface {
	StoreSms(ctx context.Context, sms *model.SmsMessage) error
	GetUserMessages(ctx context.Context, userID string) ([]model.SmsMessage, error)
}

type smsService struct {
	repo repository.SmsRepository
}

func NewSmsService(repo repository.SmsRepository) SmsService {
	return &smsService{repo: repo}
}

func (s *smsService) StoreSms(ctx context.Context, sms *model.SmsMessage) error {
	log.Printf("Storing SMS: MessageID=%s, UserID=%s, Status=%s",
		sms.MessageID, sms.UserID, sms.Status)
	return s.repo.Save(ctx, sms)
}

func (s *smsService) GetUserMessages(ctx context.Context, userID string) ([]model.SmsMessage, error) {
	log.Printf("Fetching messages for UserID=%s", userID)
	return s.repo.FindByUserID(ctx, userID)
}
