#Instructions to run the server
FROM golang:1.22-alpine AS builder

WORKDIR /app

RUN apk add --no-cache gcc musl-dev

COPY . .

RUN go mod download

RUN CGO_ENABLED=1 \
    GOOS=linux \
    GOARCH=amd64 \
    go build -o forum .

FROM alpine:latest

RUN apk add --no-cache ca-certificates

COPY --from=builder /app/forum .

COPY --from=builder /app/index.html .
COPY --from=builder /app/css ./css
COPY --from=builder /app/javascript ./javascript
COPY --from=builder /app/icon ./icon
COPY --from=builder /app/database ./database

EXPOSE 8080 
CMD ["./forum"]