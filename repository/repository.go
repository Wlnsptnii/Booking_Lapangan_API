package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound  = errors.New("data tidak ditemukan")
	ErrSlotTaken = errors.New("jadwal sudah dipesan")
)

type Court struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Booking struct {
	ID           int    `json:"id"`
	CourtID      int    `json:"court_id"`
	CustomerName string `json:"customer_name"`
	Date         string `json:"date"`
	Hour         int    `json:"hour"`
}

type Repository struct {
	DB *pgxpool.Pool
}

func (r *Repository) ListCourts(ctx context.Context) ([]Court, error) {
	rows, err := r.DB.Query(ctx, "SELECT id, name FROM courts ORDER BY id")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Court])
}

func (r *Repository) CreateBooking(ctx context.Context, b Booking) (Booking, error) {
	err := r.DB.QueryRow(ctx,
		`INSERT INTO bookings (court_id, customer_name, booking_date, booking_hour)
		 VALUES ($1, $2, $3::text::date, $4) RETURNING id`,
		b.CourtID, b.CustomerName, b.Date, b.Hour,
	).Scan(&b.ID)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // melanggar UNIQUE
			return b, ErrSlotTaken
		case "23503": // court_id tidak ada
			return b, ErrNotFound
		}
	}
	return b, err
}

func (r *Repository) GetBooking(ctx context.Context, id int) (Booking, error) {
	var b Booking
	err := r.DB.QueryRow(ctx,
		`SELECT id, court_id, customer_name, booking_date::text, booking_hour
		 FROM bookings WHERE id = $1`, id,
	).Scan(&b.ID, &b.CourtID, &b.CustomerName, &b.Date, &b.Hour)

	if errors.Is(err, pgx.ErrNoRows) {
		return b, ErrNotFound
	}
	return b, err
}