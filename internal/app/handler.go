package app

import (
	notificationpb "equi_genea_notification_service/internal/pb/api/notification"
	"equi_genea_notification_service/internal/service"
	"log"

	"github.com/execaus/equi_genea_broker_client"
)

type NotificationHandler struct {
	consumer *equi_genea_broker_client.Consumer
	service  *service.NotificationService
	notificationpb.UnimplementedNotificationServiceServer
}

func (h *NotificationHandler) consumeAccountCreation() {
	err := h.consumer.ConsumeAccountCreation(h.service.SendCreationAccountEmail)
	if err != nil {
		log.Printf("Error ConsumeAccountCreation: %v", err)
	}
}

func NewNotificationHandler(service *service.NotificationService, consumer *equi_genea_broker_client.Consumer) *NotificationHandler {
	handler := &NotificationHandler{
		service:  service,
		consumer: consumer,
	}

	go handler.consumeAccountCreation()

	return handler
}
