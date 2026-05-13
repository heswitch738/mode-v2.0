.PHONY: all build clean dev docker-up docker-down migrate

# 变量
SERVICES = gateway menu order inventory signage user member pay notify data
BINARY_DIR = ./bin
DOCKER_COMPOSE = docker-compose

# 默认目标
all: build

# 初始化项目依赖
init:
	go mod tidy

# 构建所有服务
build: $(SERVICES)

$(SERVICES):
	@echo "Building $@ service..."
	@mkdir -p $(BINARY_DIR)
	go build -o $(BINARY_DIR)/$@ ./service/$@/

# 清理
clean:
	rm -rf $(BINARY_DIR)

# 启动本地开发环境（MySQL/Redis/etcd）
dev:
	$(DOCKER_COMPOSE) -f deploy/docker-compose.yaml up -d

# 停止本地环境
dev-down:
	$(DOCKER_COMPOSE) -f deploy/docker-compose.yaml down

# 数据库迁移
migrate:
	@echo "Running migrations..."
	docker exec -i mode-v2-mysql mysql --default-character-set=utf8mb4 -u root -proot123 mode_v2 < sql/menu.sql
	docker exec -i mode-v2-mysql mysql --default-character-set=utf8mb4 -u root -proot123 mode_v2 < sql/order.sql
	docker exec -i mode-v2-mysql mysql --default-character-set=utf8mb4 -u root -proot123 mode_v2 < sql/inventory.sql
	docker exec -i mode-v2-mysql mysql --default-character-set=utf8mb4 -u root -proot123 mode_v2 < sql/user.sql
	docker exec -i mode-v2-mysql mysql --default-character-set=utf8mb4 -u root -proot123 mode_v2 < sql/member.sql
	docker exec -i mode-v2-mysql mysql --default-character-set=utf8mb4 -u root -proot123 mode_v2 < sql/pay.sql
	docker exec -i mode-v2-mysql mysql --default-character-set=utf8mb4 -u root -proot123 mode_v2 < sql/notify.sql
	docker exec -i mode-v2-mysql mysql --default-character-set=utf8mb4 -u root -proot123 mode_v2 < sql/signage.sql
	docker exec -i mode-v2-mysql mysql --default-character-set=utf8mb4 -u root -proot123 mode_v2 < sql/pay_channel_config.sql
	@echo "Migrations done"

# 启动单个服务（用法: make run-gateway）
run-%:
	go run ./service/$*/

# 构建Docker镜像
docker-build:
	@for svc in $(SERVICES); do \
		echo "Building Docker image for $$svc..."; \
		docker build -f deploy/docker/Dockerfile.$$svc -t mode-v2-$$svc:latest .; \
	done

# 启动所有服务（K8s）
k8s-deploy:
	kubectl apply -f deploy/k8s/

# 前端开发
admin-dev:
	cd web/admin && npm run dev

kds-dev:
	cd web/kds && npm run dev

signage-dev:
	cd web/signage && npm run dev

# 安装前端依赖
admin-install:
	cd web/admin && npm install

kds-install:
	cd web/kds && npm install

signage-install:
	cd web/signage && npm install

# 帮助
help:
	@echo "可用命令:"
	@echo "  make init          - 初始化Go依赖"
	@echo "  make build         - 构建所有服务"
	@echo "  make dev           - 启动本地开发环境"
	@echo "  make dev-down      - 停止本地环境"
	@echo "  make migrate       - 运行数据库迁移"
	@echo "  make run-<service> - 运行单个服务"
	@echo "  make admin-dev     - 启动管理后台前端"
	@echo "  make kds-dev       - 启动厨房端前端"
	@echo "  make docker-build  - 构建Docker镜像"
