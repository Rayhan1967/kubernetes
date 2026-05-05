FROM golang:1.21-alpine AS builder

ARG GIT_COMMIT=unknown
ARG BUILD_TIME=unknown

LABEL maintainer="devops@example.com"
LABEL org.opencontainers.image.source="https://github.com/example/devops-app"
LABEL org.opencontainers.image.description="DevOps Demo Application"
LABEL org.opencontainers.image.version="${GIT_COMMIT}"
LABEL org.opencontainers.image.created="${BUILD_TIME}"

WORKDIR /app

COPY go.mod .
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -X main.buildCommit=${GIT_COMMIT} -X main.buildTime=${BUILD_TIME}" \
    -o server .

RUN echo "Build completed at $(date)" && \
    echo "Git Commit: ${GIT_COMMIT}" && \
    echo "Build Time: ${BUILD_TIME}"

FROM alpine:3.19 AS final

ARG GIT_COMMIT=unknown

RUN apk --no-cache add \
    ca-certificates \
    tzdata \
    && adduser -D -u 1000 appuser

WORKDIR /app

COPY --from=builder /app/server .

RUN chown -R appuser:appuser /app

USER appuser

EXPOSE 8080

ENV PORT=8080
ENV GIT_COMMIT=${GIT_COMMIT}

HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget -q --spider http://localhost:8080/health || exit 1

LABEL org.opencontainers.image.source="https://github.com/example/devops-app"
LABEL org.opencontainers.image.version="1.0.0"

CMD ["./server"]