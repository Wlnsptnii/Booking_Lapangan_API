package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"booking-lapangan/repository"
)

var ErrInvalid = errors.New("isian tidak valid: nama wajib diisi, court_id lebih dari 0, " +
	"date berformat YYYY-MM-DD, hour 8 sampai 22")

type Service struct {
	Repo *repository.Repository
}

func (s *Service) ListCourts(ctx context.Context) ([]repository.Court, error) {
	return s.Repo.ListCourts(ctx)
}

func (s *Service) CreateBooking(ctx context.Context, b repository.Booking) (repository.Booking, error) {
	b.CustomerName = strings.TrimSpace(b.CustomerName)
	_, err := time.Parse("2006-01-02", b.Date)

	if b.CustomerName == "" || b.CourtID <= 0 || err != nil || b.Hour < 8 || b.Hour > 22 {
		return b, ErrInvalid
	}
	return s.Repo.CreateBooking(ctx, b)
}

func (s *Service) GetBooking(ctx context.Context, id int) (repository.Booking, error) {
	return s.Repo.GetBooking(ctx, id)
}