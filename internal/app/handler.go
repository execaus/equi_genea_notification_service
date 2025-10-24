package app

import (
	context "context"
	notificationpb "equi_genea_notification_service/internal/pb/api/notification"
	"equi_genea_notification_service/internal/service"

	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

type NotificationHandler struct {
	service *service.NotificationService
	notificationpb.UnimplementedNotificationServiceServer
}

func (h *NotificationHandler) SendCreationAccountEmail(ctx context.Context, request *notificationpb.SendCreationAccountEmailRequest) (*emptypb.Empty, error) {
	//TODO implement me
	panic("implement me")
}

func NewNotificationHandler(service *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{service: service}
}
