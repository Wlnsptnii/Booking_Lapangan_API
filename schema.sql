CREATE TABLE courts (
    id   SERIAL PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE bookings (
    id            SERIAL PRIMARY KEY,
    court_id      INT  NOT NULL REFERENCES courts(id),
    customer_name TEXT NOT NULL,
    booking_date  DATE NOT NULL,
    booking_hour  INT  NOT NULL CHECK (booking_hour BETWEEN 8 AND 22),
    UNIQUE (court_id, booking_date, booking_hour)
);

INSERT INTO courts (name) VALUES ('Lapangan A'), ('Lapangan B');
