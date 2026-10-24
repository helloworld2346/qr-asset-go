-include .env
export

APP_NAME   := qr-asset
MIGRATE_DSN := mysql://$(DB_DSN)
DB_CONTAINER := qr-mysql

.PHONY: help dev run build build-windows build-linux \  
        db-up db-down db-reset migrate-up migrate-down migrate-create \  
        seed-admin sqlc test lint tidy clean fmt vet check

help:
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
	  awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

# ---------- Run ----------

dev:
	air

run:
	go run ./cmd/server

prod:
	$(MAKE) build && ./$(APP_NAME)

# ---------- Build ----------

build:
	CGO_ENABLED=0 go build -o $(APP_NAME) ./cmd/server

build-windows:
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o $(APP_NAME).exe ./cmd/server

build-linux:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o $(APP_NAME)-linux ./cmd/server

# ---------- MySQL (docker, local dev only) ----------

db-up:
	docker run -d --name $(DB_CONTAINER) \
	  -e MYSQL_ROOT_PASSWORD=root -e MYSQL_DATABASE=qrasset \
	  -e MYSQL_USER=qr -e MYSQL_PASSWORD=qrpass123 \
	  -p 3306:3306 mysql:8.0 || docker start $(DB_CONTAINER)

db-down:
	docker stop $(DB_CONTAINER)

db-reset:
	docker exec $(DB_CONTAINER) mysql -uqr -pqrpass123 \
	  -e "DROP DATABASE IF EXISTS qrasset; CREATE DATABASE qrasset;"
	$(MAKE) migrate-up

# ---------- Migrations ----------

migrate-up:
	migrate -path migrations -database "$(MIGRATE_DSN)" up

migrate-down:
	migrate -path migrations -database "$(MIGRATE_DSN)" down 1

migrate-create:
	migrate create -ext sql -dir migrations -seq $(NAME)

# ---------- Tools ----------

seed-admin:
	go run ./cmd/server --seed-admin

sqlc:
	sqlc generate

test:
	go test ./...

lint:
	golangci-lint run

tidy:
	go mod tidy

clean:
	rm -f $(APP_NAME) $(APP_NAME).exe $(APP_NAME)-linux
	rm -rf tmp

fmt: 
	gofmt -w ./...  
  
vet:
	go vet ./...  
  
check: 
	$(MAKE) fmt  
	$(MAKE) build  
	$(MAKE) vet
