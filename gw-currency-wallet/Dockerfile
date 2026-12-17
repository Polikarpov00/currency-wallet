FROM golang:1.27 AS build
WORKDIR /src

COPY proto-exchange/go.mod proto-exchange/go.sum ./proto-exchange/
COPY gw-currency-wallet/go.mod gw-currency-wallet/go.sum ./gw-currency-wallet/
COPY go.work.sum ./
RUN go work init ./proto-exchange ./gw-currency-wallet && go mod download

COPY proto-exchange/ ./proto-exchange/
COPY gw-currency-wallet/ ./gw-currency-wallet/
RUN CGO_ENABLED=0 go build -o /out/gw-currency-wallet ./gw-currency-wallet/cmd

FROM alpine:3.21
COPY --from=build /out/gw-currency-wallet /usr/local/bin/gw-currency-wallet
EXPOSE 8080
ENTRYPOINT ["gw-currency-wallet"]