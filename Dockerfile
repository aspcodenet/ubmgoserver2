FROM golang:1.24-alpine
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY main.go ./
COPY templates ./templates
RUN go build -o main .

EXPOSE 8090
CMD ["./main"]
