# syntax=docker/dockerfile:1

ARG GO_VERSION=1.27

# ---------- Stage 1: Build ----------
FROM golang:${GO_VERSION}-alpine AS builder
WORKDIR /src

# Only dependency
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux \
    go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# ---------- Stage 2: Run ----------
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/server /server

USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/server"]