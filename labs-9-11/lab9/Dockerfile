FROM golang:1.22.12-alpine AS builder
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/hash-service .

FROM alpine:3.19 AS alpine
COPY --from=builder /out/hash-service /hash-service
USER 65532:65532
EXPOSE 8080
HEALTHCHECK --interval=3s --timeout=2s --start-period=2s --retries=3 CMD ["/hash-service", "-healthcheck"]
ENTRYPOINT ["/hash-service"]

FROM gcr.io/distroless/static-debian12:nonroot AS distroless
COPY --from=builder /out/hash-service /hash-service
USER nonroot:nonroot
EXPOSE 8080
HEALTHCHECK --interval=3s --timeout=2s --start-period=2s --retries=3 CMD ["/hash-service", "-healthcheck"]
ENTRYPOINT ["/hash-service"]
