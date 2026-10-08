FROM golang:1.25.1 AS build
WORKDIR /app

COPY . .
RUN CGO_ENABLED=0 go build -o server .
FROM alpine:3.22
WORKDIR /app
COPY --from=build /app/server .
EXPOSE 8000
CMD ["./server"]