# Основные команды проекта RentEstate
.PHONY: proto gql test up down seed web-dev k8s-images k8s-deploy

# Генерация gRPC-кода из proto/ (нужны protoc, protoc-gen-go, protoc-gen-go-grpc)
proto:
	protoc -I proto --go_out=gen/go --go_opt=paths=source_relative \
	  --go-grpc_out=gen/go --go-grpc_opt=paths=source_relative $$(find proto -name '*.proto')

# Генерация GraphQL-кода шлюза по схеме (gqlgen)
gql:
	cd gateway && go run github.com/99designs/gqlgen generate

test:
	go vet ./... && go test ./...

# Вся система в Docker: http://localhost:3000
up:
	docker compose up --build -d

down:
	docker compose down

# Демонстрационные данные (после make up)
seed:
	python scripts/seed.py http://localhost:3000

web-dev:
	cd web && npm install && npm run dev

# Kubernetes (minikube): собрать образы внутри minikube и применить манифесты
k8s-images:
	eval $$(minikube docker-env) && docker compose build

k8s-deploy:
	kubectl apply -k deploy/k8s
