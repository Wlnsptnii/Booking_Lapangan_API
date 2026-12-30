package main

import (
	"context"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"booking-lapangan/handler"
	"booking-lapangan/repository"
	"booking-lapangan/service"
)

func main() {
	ctx := context.Background()

	db, err := pgxpool.New(ctx, "postgres://app:app@localhost:5433/booking")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		log.Fatal("database belum siap: ", err)
	}

	repo := &repository.Repository{DB: db}
	svc := &service.Service{Repo: repo}
	h := &handler.Handler{Service: svc}

	log.Println("server berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", h.Routes()))
}