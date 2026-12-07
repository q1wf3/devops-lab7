FROM golang:1.22.12-alpine AS builder
WORKDIR /src
COPY ticket-service/go.mod ticket-service/go.sum ./
RUN go mod download
COPY ticket-service/ ./
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/server ./order

FROM alpine:3.20
COPY --from=builder /out/server /app/server
USER 65532:65532
EXPOSE 8080 9090
ENTRYPOINT ["/app/server"]
