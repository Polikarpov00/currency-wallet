FROM golang:1.27 AS build

WORKDIR /src/gw-notification

COPY gw-notification/go.mod gw-notification/go.sum ./
RUN go mod download

COPY gw-notification/ ./
RUN CGO_ENABLED=0 go build -o /out/gw-notification ./cmd

FROM alpine:3.21
COPY --from=build /out/gw-notification /usr/local/bin/gw-notification
ENTRYPOINT ["gw-notification"]