.PHONY: all build install clean run test fmt

# 変数
BINARY_NAME=trk
CMD_PATH=./cmd/vscode-tracker
GOPATH ?= $(shell go env GOPATH)

# デフォルトターゲット
all: install

# バイナリをビルド
build: fmt
	@echo "Building ${BINARY_NAME}..."
	@go build -o ${BINARY_NAME} ${CMD_PATH}

# バイナリを $GOPATH/bin にインストール
install: fmt
	@echo "Installing ${BINARY_NAME} to ${GOPATH}/bin..."
	@go build -o ${GOPATH}/bin/${BINARY_NAME} ${CMD_PATH}

# ビルドされたバイナリを削除
clean:
	@echo "Cleaning up..."
	@rm -f ${BINARY_NAME}

# プログラムを実行
run:
	@CGO_ENABLED=1 go run ${CMD_PATH}

# テストを実行
test:
	@go test ./...

# コードをフォーマット
fmt:
	@go fmt ./...
