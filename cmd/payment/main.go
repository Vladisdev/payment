package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"github.com/google/uuid"

	"github.com/Vladisdev/payment/internal/interceptor"
	paymentv1 "github.com/Vladisdev/payment/pkg/proto/payment/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const port = 50052

type paymentService struct {
	paymentv1.UnimplementedPaymentServiceServer
}

func (s *paymentService) PayOrder(
	_ context.Context,
	req *paymentv1.PayOrderRequest,
) (*paymentv1.PayOrderResponse, error) {
	transactionUUID := uuid.New()

	log.Printf("Оплата прошла успешно, transaction_uuid: %s\n", transactionUUID)
	return &paymentv1.PayOrderResponse{
		TransactionUuid: transactionUUID.String(),
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatalf("failed to listen: %v\n", err)
		return
	}

	s := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.GRPCLoggerInterceptor(),
			interceptor.GRPCValidateInterceptor(),
		),
	)
	service := &paymentService{}

	paymentv1.RegisterPaymentServiceServer(s, service)
	reflection.Register(s)

	go func() {
		log.Printf("gRPC server listening at %v\n", lis.Addr())
		if err := s.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v\n", err)
		}
	}()

	notifyCtx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	defer cancel()
	<-notifyCtx.Done()
	log.Println("Shutting down server...")

	s.GracefulStop()
	if err := lis.Close(); err != nil {
		log.Printf("failed to close listener: %v\n", err)
	}

	log.Println("Server gracefully stopped")
}
