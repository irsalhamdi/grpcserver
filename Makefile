PROTO_DIR=./proto

PROTO_FILES=$(PROTO_DIR)/greeter.proto

PROTOC_GEN_GO=$(shell which protoc-gen-go)
PROTOC_GEN_GO_GRPC=$(shell which protoc-gen-go-grpc)

proto:
ifeq ($(PROTOC_GEN_GO),)
	$(error "protoc-gen-go belum terpasang. Jalankan: go install google.golang.org/protobuf/cmd/protoc-gen-go@latest")
endif
ifeq ($(PROTOC_GEN_GO_GRPC),)
	$(error "protoc-gen-go-grpc belum terpasang. Jalankan: go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest")
endif
	protoc --proto_path=$(PROTO_DIR) \
		--go_out=$(PROTO_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(PROTO_DIR) --go-grpc_opt=paths=source_relative \
		$(PROTO_FILES)

run-server:
	go run ./server/main.go

run-client:
	go run ./client/main.go

clean:
	rm -f $(PROTO_DIR)/*.pb.go
