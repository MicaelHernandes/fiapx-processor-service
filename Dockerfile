FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/processor-service ./cmd/processor-service

FROM alpine:3.22
RUN apk add --no-cache ffmpeg ca-certificates && adduser -D -u 10001 worker
USER worker
COPY --from=build /out/processor-service /processor-service
EXPOSE 8081
ENTRYPOINT ["/processor-service"]
