#!/bin/bash

# Path ไปยังโฟลเดอร์ .proto
PROTO_DIR="./proto"

# Output for backend
BACKEND_OUT="./backend/proto"
# Output for containerHost
HOST_OUT="./containerHost/proto"

# Create directories if not exists
mkdir -p "$BACKEND_OUT"
mkdir -p "$HOST_OUT"

# Generate function
generate() {
    local OUT_DIR=$1

    echo "Generating stubs into $OUT_DIR"

    protoc -I "$PROTO_DIR" \
        --go_out="$OUT_DIR" \
        --go_opt=paths=source_relative \
        --go-grpc_out="$OUT_DIR" \
        --go-grpc_opt=paths=source_relative \
        "$PROTO_DIR"/*.proto
}

# Run generator for both folders
generate "$BACKEND_OUT"
generate "$HOST_OUT"

