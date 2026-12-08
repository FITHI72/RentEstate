# Единый Dockerfile для всех Go-сервисов (многоэтапная сборка).
# Сервис выбирается аргументом SERVICE, например:
#   docker build --build-arg SERVICE=services/auth -t rentestate/auth-service .
ARG GO_VERSION=1.24

FROM golang:${GO_VERSION}-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOFLAGS=-mod=mod
# сначала зависимости — этот слой кэшируется, пока не меняется go.mod/go.sum
COPY go.mod go.sum* ./
RUN --mount=type=cache,target=/go/pkg/mod if [ -s go.sum ]; then go mod download; fi
COPY . .
ARG SERVICE
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    ([ -s go.sum ] || go mod tidy) && \
    go build -trimpath -ldflags="-s -w" -o /out/app ./${SERVICE}

# минимальный образ без shell и пакетного менеджера, запуск не от root
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
USER nonroot:nonroot
ENTRYPOINT ["/app"]
