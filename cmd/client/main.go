package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	demov1 "github.com/chalex2k/grpc-tutorial/internal/gen/demo/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

const addr = "localhost:50051"

func main() {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("dial error: %v", err)
	}
	defer conn.Close()

	client := demov1.NewDemoServiceClient(conn)

	if err := runUnary(client); err != nil {
		log.Fatalf("unary failed: %v", err)
	}
	if err := runServerStream(client); err != nil {
		log.Fatalf("server stream failed: %v", err)
	}
	if err := runClientStream(client); err != nil {
		log.Fatalf("client stream failed: %v", err)
	}
	if err := runBidi(client); err != nil {
		log.Fatalf("bidi failed: %v", err)
	}
	if err := runDeadline(client); err != nil {
		log.Fatalf("deadline demo failed: %v", err)
	}
}

func baseContext() context.Context {
	ctx := context.Background()
	ctx = metadata.AppendToOutgoingContext(ctx,
		"authorization", "Bearer demo-token",
		"x-request-id", "demo-request-42",
	)
	return ctx
}

func runUnary(client demov1.DemoServiceClient) error {
	resp, err := client.Echo(baseContext(), &demov1.EchoRequest{Message: "hello grpc"})
	if err != nil {
		return err
	}
	fmt.Printf("Unary Echo => message=%q request_id=%q\n", resp.GetMessage(), resp.GetRequestId())
	return nil
}

func runServerStream(client demov1.DemoServiceClient) error {
	stream, err := client.ServerStreamCountdown(baseContext(), &demov1.CountdownRequest{From: 5})
	if err != nil {
		return err
	}
	fmt.Println("Server stream countdown:")
	for {
		item, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		fmt.Printf("  -> %d\n", item.GetValue())
	}
	return nil
}

func runClientStream(client demov1.DemoServiceClient) error {
	stream, err := client.ClientStreamSum(baseContext())
	if err != nil {
		return err
	}
	for _, n := range []int64{10, 20, 30, 40} {
		if err := stream.Send(&demov1.SumRequest{Value: n}); err != nil {
			return err
		}
	}
	resp, err := stream.CloseAndRecv()
	if err != nil {
		return err
	}
	fmt.Printf("Client stream sum => total=%d count=%d\n", resp.GetTotal(), resp.GetCount())
	return nil
}

func runBidi(client demov1.DemoServiceClient) error {
	stream, err := client.BidiChat(baseContext())
	if err != nil {
		return err
	}
	messages := []string{"first message", "second message", "third message"}

	errCh := make(chan error, 1)
	go func() {
		for {
			msg, err := stream.Recv()
			if err == io.EOF {
				errCh <- nil
				return
			}
			if err != nil {
				errCh <- err
				return
			}
			fmt.Printf("Bidi recv => %s\n", msg.GetText())
		}
	}()

	for _, text := range messages {
		if err := stream.Send(&demov1.ChatMessage{User: "client", Text: text}); err != nil {
			return err
		}
	}
	if err := stream.CloseSend(); err != nil {
		return err
	}

	return <-errCh
}

func runDeadline(client demov1.DemoServiceClient) error {
	ctx, cancel := context.WithTimeout(baseContext(), 1*time.Second)
	defer cancel()

	_, err := client.SlowOperation(ctx, &demov1.SlowRequest{WaitSeconds: 3})
	fmt.Printf("Deadline demo => error=%v\n", err)
	return nil
}
