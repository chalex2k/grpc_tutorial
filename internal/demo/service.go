package demo

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	demov1 "github.com/chalex2k/grpc-tutorial/internal/gen/demo/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type Service struct {
	demov1.UnimplementedDemoServiceServer
}

func (s *Service) Echo(ctx context.Context, req *demov1.EchoRequest) (*demov1.EchoResponse, error) {
	msg := strings.TrimSpace(req.GetMessage())
	if msg == "" {
		return nil, status.Error(codes.InvalidArgument, "message must not be empty")
	}

	requestID := "unknown"
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if values := md.Get("x-request-id"); len(values) > 0 {
			requestID = values[0]
		}
	}

	return &demov1.EchoResponse{Message: "echo: " + msg, RequestId: requestID}, nil
}

func (s *Service) ServerStreamCountdown(req *demov1.CountdownRequest, stream demov1.DemoService_ServerStreamCountdownServer) error {
	from := req.GetFrom()
	if from <= 0 {
		return status.Error(codes.InvalidArgument, "from must be > 0")
	}

	for i := from; i >= 1; i-- {
		if err := stream.Send(&demov1.CountdownResponse{Value: i}); err != nil {
			return err
		}
		time.Sleep(300 * time.Millisecond)
	}
	return nil
}

func (s *Service) ClientStreamSum(stream demov1.DemoService_ClientStreamSumServer) error {
	var total int64
	var count int32
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return stream.SendAndClose(&demov1.SumResponse{Total: total, Count: count})
		}
		if err != nil {
			return err
		}
		total += req.GetValue()
		count++
	}
}

func (s *Service) BidiChat(stream demov1.DemoService_BidiChatServer) error {
	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if strings.TrimSpace(msg.GetText()) == "" {
			return status.Error(codes.InvalidArgument, "chat text must not be empty")
		}
		response := &demov1.ChatMessage{
			User: "server",
			Text: fmt.Sprintf("[%s] %s", msg.GetUser(), strings.ToUpper(msg.GetText())),
		}
		if err := stream.Send(response); err != nil {
			return err
		}
	}
}

func (s *Service) SlowOperation(ctx context.Context, req *demov1.SlowRequest) (*demov1.SlowResponse, error) {
	wait := time.Duration(req.GetWaitSeconds()) * time.Second
	if wait <= 0 {
		wait = 2 * time.Second
	}

	select {
	case <-time.After(wait):
		return &demov1.SlowResponse{Status: "completed"}, nil
	case <-ctx.Done():
		return nil, status.Error(codes.DeadlineExceeded, "operation canceled by deadline")
	}
}
