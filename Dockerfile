FROM golang:1.27-alpine as builder
LABEL author="Fady"
LABEL description="ASCII art web server"
LABEL version="1.0"
WORKDIR /app
COPY go.mod /app/
COPY . .
RUN CGO_ENABLED=0 go build -o server .
FROM scratch
WORKDIR /app
COPY --from=builder /app/server .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/banners ./banners
COPY --from=builder /app/static ./static

EXPOSE 8080
CMD ["./server"]
