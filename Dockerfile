# syntax=docker/dockerfile:1

FROM golang:1.27.4-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# 01cloud-store's NewStore() requires a .env file to exist, so ship an empty one.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/external-secret . \
    && touch /out/.env

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /out/external-secret /app/external-secret
COPY --from=builder /out/.env /app/.env
USER nonroot:nonroot
ENTRYPOINT ["/app/external-secret"]
