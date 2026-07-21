FROM golang:1.22-alpine AS builder

ARG SERVICE

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN cd cmd/${SERVICE} && CGO_ENABLED=0 GOOS=linux go build -o /app/bin/server .

FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata
ENV TZ=Asia/Shanghai

WORKDIR /app
COPY --from=builder /app/bin/server .
COPY --from=builder /app/config.yaml .

EXPOSE 8080
CMD ["./server", "-config", "config.yaml"]
