# STEP 1 — Build the Go binary
FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o url_shortner main.go

# STEP 2 — Create a lightweight image to run the binary
FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/url_shortner .

COPY ./frontend ./frontend
COPY .env .env

EXPOSE 8080

CMD ["./url_shortner"]
