package main

import (
	"context"
	"log"
	"net"
	"strings"
	"time"

	demov1 "github.com/chalex2k/grpc-tutorial/internal/gen/demo/v1"
	"github.com/chalex2k/grpc-tutorial/internal/demo"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const addr = ":50051"

func main() {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("listen error: %v", err)
	}

	s := grpc.NewServer(
		grpc.ChainUnaryInterceptor(authUnaryInterceptor, loggingUnaryInterceptor),
		grpc.ChainStreamInterceptor(authStreamInterceptor, loggingStreamInterceptor),
	)
	demov1.RegisterDemoServiceServer(s, &demo.Service{})

	log.Printf("gRPC server listening on %s", addr)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("serve error: %v", err)
	}
}

func authUnaryInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	if err := verifyAuth(ctx); err != nil {
		return nil, err
	}
	return handler(ctx, req)
}

func loggingUnaryInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	log.Printf("unary method=%s duration=%s err=%v", info.FullMethod, time.Since(start), err)
	return resp, err
}

func authStreamInterceptor(
	srv any,
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {
	if err := verifyAuth(ss.Context()); err != nil {
		return err
	}
	return handler(srv, ss)
}

func loggingStreamInterceptor(
	srv any,
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {
	start := time.Now()
	err := handler(srv, ss)
	log.Printf(
		"stream method=%s client_stream=%v server_stream=%v duration=%s err=%v",
		info.FullMethod,
		info.IsClientStream,
		info.IsServerStream,
		time.Since(start),
		err,
	)
	return err
}

func verifyAuth(ctx context.Context) error {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "missing metadata")
	}
	auth := md.Get("authorization")
	if len(auth) == 0 {
		return status.Error(codes.Unauthenticated, "missing authorization metadata")
	}
	if strings.TrimSpace(auth[0]) != "Bearer demo-token" {
		return status.Error(codes.PermissionDenied, "invalid token")
	}
	return nil
}
