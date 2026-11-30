FROM golang:1.27-alpine AS build
WORKDIR /src

# Сначала зависимости: этот слой кешируется, пока go.mod/go.sum не менялись
COPY go.mod go.sum ./
RUN go mod download

# Потом код (общий + этого сервиса)
COPY gen/ ./gen/
COPY internal/ ./internal/

COPY services/jwt-auth/ ./services/jwt-auth/
RUN CGO_ENABLED=0 go build -o /out/jwt-auth ./services/jwt-auth/src/gRPC

# --- Этап запуска ---
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/jwt-auth /jwt-auth
COPY --from=build /src/services/jwt-auth/internal/storage/migrations /internal/storage/migrations
USER nonroot:nonroot
ENTRYPOINT ["/jwt-auth"]