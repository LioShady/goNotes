FROM golang:1.27-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY gen/ ./gen/
COPY internal/ ./internal/

COPY services/api-gateway/ ./services/api-gateway/
RUN CGO_ENABLED=0 go build -o /out/api-gateway ./services/api-gateway/src

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api-gateway /api-gateway
USER nonroot:nonroot
ENTRYPOINT ["/api-gateway"]