.PHONY: help build run test lint clean proto migrate seed docker-up docker-down

# 默认目标
help:
	@echo "E-Commerce AI Agent - Makefile"
	@echo ""
	@echo "Usage:"
	@echo "  make build         编译所有服务"
	@echo "  make run           启动网关 (开发模式)"
	@echo "  make run-gateway   启动网关"
	@echo "  make run-user      启动用户服务"
	@echo "  make run-order     启动订单服务"
	@echo "  make run-agent     启动 AI Agent 服务"
	@echo "  make test          运行所有测试"
	@echo "  make lint          代码检查"
	@echo "  make proto         生成 protobuf 代码"
	@echo "  make migrate       数据库迁移"
	@echo "  make docker-up     启动 Docker Compose 基础设施"
	@echo "  make docker-down   停止 Docker Compose"

# ==================== 构建 ====================

build: build-gateway build-user build-order build-logistics build-warehouse build-shipment build-return build-notify build-analytics build-agent

build-gateway:
	cd cmd/gateway && go build -o ../../bin/gateway .

build-user:
	cd cmd/user && go build -o ../../bin/user .

build-order:
	cd cmd/order && go build -o ../../bin/order .

build-logistics:
	cd cmd/logistics && go build -o ../../bin/logistics .

build-warehouse:
	cd cmd/warehouse && go build -o ../../bin/warehouse .

build-shipment:
	cd cmd/shipment && go build -o ../../bin/shipment .

build-return:
	cd cmd/return && go build -o ../../bin/return .

build-notify:
	cd cmd/notify && go build -o ../../bin/notify .

build-analytics:
	cd cmd/analytics && go build -o ../../bin/analytics .

build-agent:
	cd cmd/ai-agent && go build -o ../../bin/ai-agent .

# ==================== 运行 ====================

run: run-gateway

run-gateway:
	go run cmd/gateway/main.go -config config.yaml

run-user:
	go run cmd/user/main.go -config config.yaml

run-order:
	go run cmd/order/main.go -config config.yaml

run-agent:
	go run cmd/ai-agent/main.go -config config.yaml

# ==================== 测试 ====================

test:
	go test ./... -v -cover -race -timeout 60s

test-unit:
	go test ./... -v -short -timeout 30s

test-integration:
	go test ./... -v -tags=integration -timeout 120s

# ==================== 代码质量 ====================

lint:
	golangci-lint run ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

# ==================== 代码生成 ====================

proto:
	protoc --go_out=. --go-grpc_out=. proto/*.proto

# ==================== 数据库 ====================

migrate:
	mysql -h localhost -u root -proot123 ecommerce < scripts/migrate.sql

seed:
	mysql -h localhost -u root -proot123 ecommerce < scripts/seed.sql

# ==================== Docker ====================

docker-up:
	docker-compose -f deploy/docker/docker-compose.yml up -d

docker-down:
	docker-compose -f deploy/docker/docker-compose.yml down

# ==================== 工具 ====================

clean:
	rm -rf bin/

mod:
	go mod tidy
	go mod download
