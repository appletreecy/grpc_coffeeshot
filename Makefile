PROTO_DIR=proto
OUT_DIR=.

.PHONY proto run-server run-client test

proto:
protoc -I=$(PROTO_DIR) \
--go_out=$(OUT_DIR) --go_opt=paths=source_relative \
--go-grpc_out=$(OUT_DIR) --go-grpc_opt=paths=source_relative \
$(PROTO_DIR)/coffee/v1/coffee.proto


run-server:
go run ./cmd/server


run-client:
go run ./cmd/client


test:
go test ./...