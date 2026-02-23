# Build stage
FROM golang:1.24 AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go env -w GOPROXY=direct
RUN go mod download
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o todo-app .

# Runtime stage - utiliser alpine qui est plus léger et plus fiable
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=build /app/todo-app ./todo-app
RUN chmod +x ./todo-app
EXPOSE 8080
CMD ["./todo-app"]