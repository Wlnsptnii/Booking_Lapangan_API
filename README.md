# Booking Lapangan API

REST API booking lapangan dengan Go dan PostgreSQL.

## Prasyarat
- Go 1.27
- Docker Desktop

## Cara Menjalankan
    git clone https://github.com/Wlnsptnii/Booking_Lapangan_API.git
    cd Booking_Lapangan_API
    docker compose up -d
    go run .

Server berjalan di http://localhost:8080

## Endpoint
- GET /courts
- POST /bookings
- GET /bookings/{id}

## Contoh body POST /bookings
    {"court_id":1,"customer_name":"Wulan","date":"2026-12-31","hour":10}

## Aturan
Satu lapangan pada tanggal dan jam yang sama hanya dapat dipesan satu kali,
dijaga dengan UNIQUE di database.
