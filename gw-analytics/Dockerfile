FROM golang:1.27 AS build

WORKDIR /src/gw-analytics

COPY gw-analytics/go.mod gw-analytics/go.sum ./
RUN go mod download

COPY gw-analytics/ ./
RUN CGO_ENABLED=0 go build -o /out/gw-analytics ./cmd

FROM alpine:3.21
COPY --from=build /out/gw-analytics /usr/local/bin/gw-analytics
EXPOSE 8082
ENTRYPOINT ["gw-analytics"]