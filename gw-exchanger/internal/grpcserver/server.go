package grpcserver

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/Polikarpov00/gw-exchanger/internal/storages"
	"github.com/Polikarpov00/proto-exchange/exchange"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var _ exchange.ExchangeServiceServer = (*Server)(nil)

type Server struct {
	exchange.UnimplementedExchangeServiceServer
	storage storages.Storage
	log     *slog.Logger
}

func New(storage storages.Storage, log *slog.Logger) *Server {
	return &Server{storage: storage, log: log}
}

func (s *Server) GetExchangeRates(ctx context.Context, _ *exchange.Empty) (*exchange.ExchangeRatesResponse, error) {
	rates, err := s.storage.GetAllRates(ctx)
	if err != nil {
		s.log.Error("get all rates", slog.Any("error", err))
		return nil, status.Error(codes.Internal, "internal error")
	}
	return &exchange.ExchangeRatesResponse{Rates: rates}, nil
}

func (s *Server) GetExchangeRateForCurrency(ctx context.Context, req *exchange.CurrencyRequest) (*exchange.ExchangeRateResponse, error) {
	from := strings.ToUpper(strings.TrimSpace(req.GetFromCurrency()))
	to := strings.ToUpper(strings.TrimSpace(req.GetToCurrency()))

	if from == "" || to == "" {
		return nil, status.Error(codes.InvalidArgument, "from_currency and to_currency are required")
	}
	rateFrom, err := s.storage.GetRate(ctx, from)
	if err != nil {
		return nil, s.toStatus(err, from)
	}

	rateTo, err := s.storage.GetRate(ctx, to)
	if err != nil {
		return nil, s.toStatus(err, to)
	}

	if rateFrom == 0 {
		s.log.Error("zero rate in db", slog.String("currency", from))
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &exchange.ExchangeRateResponse{FromCurrency: from, ToCurrency: to, Rate: rateTo / rateFrom}, nil
}

func (s *Server) toStatus(err error, code string) error {
	if errors.Is(err, storages.ErrCurrencyNotFound) {
		return status.Errorf(codes.NotFound, "currency %s not found", code)
	}
	s.log.Error("get rate", slog.String("currency", code), slog.Any("error", err))
	return status.Error(codes.Internal, "internal error")
}
