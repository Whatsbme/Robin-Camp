.PHONY: docker-up docker-down test-e2e clean build

# 默认目标
all: docker-up

# 构建并启动所有容器
docker-up:
	@echo "Building and starting all containers..."
	docker-compose up -d --build
	@echo "Waiting for services to be ready..."
	@sleep 10
	@echo "Services are ready!"

# 停止并清理容器
docker-down:
	@echo "Stopping and cleaning up containers..."
	docker-compose down -v
	@echo "Cleanup completed!"

# 运行端到端测试
test-e2e:
	@echo "Running end-to-end tests..."
	@chmod +x e2e-test.sh
	@./e2e-test.sh

# 清理Docker资源
clean:
	@echo "Cleaning up Docker resources..."
	docker-compose down -v --rmi all
	docker system prune -f

# 构建应用
build:
	@echo "Building application..."
	go build -o bin/main .

# 运行本地开发服务器
dev:
	@echo "Starting development server..."
	go run main.go

# 安装依赖
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# 运行测试
test:
	@echo "Running tests..."
	go test ./...

# 查看日志
logs:
	@echo "Showing application logs..."
	docker-compose logs -f app

# 查看数据库日志
logs-db:
	@echo "Showing database logs..."
	docker-compose logs -f db

# 进入应用容器
shell:
	@echo "Entering application container..."
	docker-compose exec app sh

# 进入数据库容器
shell-db:
	@echo "Entering database container..."
	docker-compose exec db psql -U app -d movies_db

