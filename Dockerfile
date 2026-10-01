# --- Stage 1: Build ---
FROM golang:alpine AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy go.mod and download dependencies first.
# This maximizes layer cache reuse; Docker will only re-run this step if go.mod changes.
COPY go.mod ./
# COPY go.sum ./  # Uncomment if you have a go.sum file
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the binary. CGO_ENABLED=0 ensures a static binary, which is safer and more portable.
RUN CGO_ENABLED=0 GOOS=linux go build -o ascii-art-web main.go

# --- Stage 2: Run ---
FROM alpine:latest

# Set working directory for the final image
WORKDIR /app

# Add metadata labels
LABEL maintainer="Amir"
LABEL version="1.0"
LABEL description="Containerized ASCII Art Web Server in Go"

# Create a non-root user and group for security best practices
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# Copy the binary from the builder stage
COPY --from=builder /app/ascii-art-web .

# Copy the required runtime files
# Based on your main.go, your banners are in a "banners" directory. 
COPY --from=builder /app/templates/ ./templates/
COPY --from=builder /app/static/ ./static/
COPY --from=builder /app/banners/ ./banners/

# Change ownership of the files to the non-root user
RUN chown -R appuser:appgroup /app

# Switch to the non-root user
USER appuser

# Expose the port the server listens on
EXPOSE 8080

# Define the command to run when the container starts
CMD ["./ascii-art-web"]