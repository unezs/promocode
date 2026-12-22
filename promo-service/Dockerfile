FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /promo ./cmd/app

FROM alpine:3.22
WORKDIR /app
COPY --from=build /promo .
COPY config.yaml .
COPY internal/pb/swagger ./internal/pb/swagger
USER 10001
EXPOSE 8080 50051
CMD ["./promo"]
