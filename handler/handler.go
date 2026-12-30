package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"booking-lapangan/repository"
	"booking-lapangan/service"
)

type Handler struct {
	Service *service.Service
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /courts", h.listCourts)
	mux.HandleFunc("POST /bookings", h.createBooking)
	mux.HandleFunc("GET /bookings/{id}", h.getBooking)
	return mux
}

func (h *Handler) listCourts(w http.ResponseWriter, r *http.Request) {
	courts, err := h.Service.ListCourts(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, courts)
}

func (h *Handler) createBooking(w http.ResponseWriter, r *http.Request) {
	var input repository.Booking
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON tidak valid"})
		return
	}

	booking, err := h.Service.CreateBooking(r.Context(), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, booking)
}

func (h *Handler) getBooking(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id harus angka"})
		return
	}

	booking, err := h.Service.GetBooking(r.Context(), int(id))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, booking)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "terjadi kesalahan pada server"

	switch {
	case errors.Is(err, service.ErrInvalid):
		status, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, repository.ErrNotFound):
		status, message = http.StatusNotFound, err.Error()
	case errors.Is(err, repository.ErrSlotTaken):
		status, message = http.StatusConflict, err.Error()
	default:
		log.Println(err)
	}
	writeJSON(w, status, map[string]string{"error": message})
}