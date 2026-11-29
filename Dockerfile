# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/mlpipe ./cmd/mlpipe

FROM alpine:3.22
RUN adduser -D -u 10001 app
COPY --from=build /out/mlpipe /usr/local/bin/mlpipe
USER app
ENTRYPOINT ["mlpipe"]
