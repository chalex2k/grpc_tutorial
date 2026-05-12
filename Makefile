.PHONY: proto proto-check

MODULE := github.com/chalex2k/grpc-tutorial
PROTO_FILE := api/demo/v1/demo.proto

proto:
	PATH="$(shell go env GOPATH)/bin:$$PATH" protoc -I api \
		--go_out=. --go_opt=module=$(MODULE) \
		--go-grpc_out=. --go-grpc_opt=module=$(MODULE) \
		$(PROTO_FILE)

proto-check: proto
	go mod tidy
	go build ./...
