FROM golang:1.25.1 AS build
WORKDIR /app

COPY . .
RUN go build -o server .