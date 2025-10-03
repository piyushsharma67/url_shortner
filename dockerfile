# === Builder image (with Air and Go installed) ===
FROM golang:1.25.1-trixie AS builder

# Install required packages (git, curl) for go mod and Air
#RUN apk add --no-cache git curl

# Set working directory
WORKDIR /app

# Install Air (hot reload tool)
RUN go install github.com/air-verse/air@latest

# Copy go.mod and go.sum
COPY go.mod go.sum ./

# Download Go dependencies
RUN go mod download

# Copy the rest of the application
COPY . .

# === Final image ===
FROM golang:1.25.1-trixie

# Install certificates and other tools
#RUN apk add --no-cache ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy source code and Air binary from builder
COPY --from=builder /app /app
COPY --from=builder /go/bin/air /usr/local/bin/air

# Expose app port
EXPOSE 3000

# Use Air as the entrypoint
CMD ["air"]
