# syntax=docker/dockerfile:1
FROM golang:1.27-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY gen/ ./gen/
COPY internal/ ./internal/
COPY services/notes/ ./services/notes/

# Собираем main.go из src/gRPC (или src/main.go, проверьте свой путь)
RUN CGO_ENABLED=0 go build -o /out/notes-svc ./services/notes/src/gRPC/main.go

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/notes-svc /notes-svc

COPY --from=build /src/services/notes/internal/storage/migrations /internal/storage/migrations
USER nonroot:nonroot
ENTRYPOINT ["/notes-svc"]