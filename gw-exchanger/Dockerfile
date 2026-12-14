FROM golang:1.27 AS build
WORKDIR /src

COPY proto-exchange/go.mod proto-exchange/go.sum ./proto-exchange/
COPY gw-exchanger/go.mod gw-exchanger/go.sum ./gw-exchanger/
COPY go.work.sum ./
RUN go work init ./proto-exchange ./gw-exchanger && go mod download

COPY proto-exchange/ ./proto-exchange/
COPY gw-exchanger/ ./gw-exchanger/
RUN CGO_ENABLED=0 go build -o /out/gw-exchanger ./gw-exchanger/cmd

FROM alpine:3.21
COPY --from=build /out/gw-exchanger /usr/local/bin/gw-exchanger
EXPOSE 50051
ENTRYPOINT ["gw-exchanger"]
