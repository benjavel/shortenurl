# Start from the official Go image
FROM golang:1.22-alpine

# Set the working directory
WORKDIR /app

# Copy go.mod and go.sum and download dependencies
COPY go.mod go.sum ./
RUN go build -o main ./cmd/server/main.go

# Copy the rest of the source code
COPY . .

# Build the application
RUN go build -o main .

# Run the binary
CMD ["./main"]