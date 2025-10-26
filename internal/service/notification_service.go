package service

import (
	"fmt"

	"github.com/execaus/equi_genea_broker_client"
)

type NotificationService struct {
}

func (s *NotificationService) SendCreationAccountEmail(event *equi_genea_broker_client.AccountCreationEvent) error {
	fmt.Printf("%s:%s\n", event.Email, event.Password)

	return nil
}

func NewNotificationService() *NotificationService {
	return &NotificationService{}
}
