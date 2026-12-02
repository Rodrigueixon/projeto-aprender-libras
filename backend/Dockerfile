# syntax=docker/dockerfile:1

FROM golang:alpine AS builder

WORKDIR /src

RUN apk add --no-cache ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG APP_VERSION=0.1.0
ARG GIT_COMMIT=unknown

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w -X main.buildVersion=${APP_VERSION} -X main.buildCommit=${GIT_COMMIT}" \
    -o /out/sinaliza-api \
    ./cmd/api

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S sinaliza \
    && adduser -S -G sinaliza sinaliza

WORKDIR /app

COPY --from=builder /out/sinaliza-api /app/sinaliza-api

USER sinaliza

EXPOSE 8080

ENTRYPOINT ["/app/sinaliza-api"]
