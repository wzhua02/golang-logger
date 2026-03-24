# Build stage
FROM golang:1.26.1 AS builder

WORKDIR /app

COPY go.work ./
COPY logger/core/* logger/core/
COPY logger/zap/* logger/zap/

RUN go work sync \
    && cd logger/core && go mod tidy \
    && cd ../zap && go mod tidy

RUN go test ./logger/core/... \
    && go test ./logger/zap/...