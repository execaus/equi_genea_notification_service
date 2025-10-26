package main

import (
	notificationpb "equi_genea_notification_service/internal/pb/api/notification"

	"equi_genea_notification_service/config"
	"equi_genea_notification_service/internal/app"
	"equi_genea_notification_service/internal/service"

	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/execaus/equi_genea_broker_client"
	"google.golang.org/grpc"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	grpcServer := grpc.NewServer()
	notificationService := service.NewNotificationService()
	consumer, err := equi_genea_broker_client.NewConsumer(cfg.Broker.Host, cfg.Broker.Port, equi_genea_broker_client.NotificationServiceGroupID)
	if err != nil {
		log.Fatalf("Failed to create producer: %v", err)
	}

	handler := app.NewNotificationHandler(notificationService, consumer)

	notificationpb.RegisterNotificationServiceServer(grpcServer, handler)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go runServer(grpcServer, cfg)

	<-stop
	fmt.Println("\nShutting down gracefully...")

	grpcServer.GracefulStop()
	consumer.Close()

	fmt.Println("Server stopped")
}

func runServer(grpcServer *grpc.Server, cfg *config.Config) {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.Server.Port))
	if err != nil {
		log.Fatalf("Ошибка при запуске сервера: %v", err)
	}
	fmt.Printf("Starting gRPC server on port %s...\n", cfg.Server.Port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve gRPC: %v", err)
	}
}
