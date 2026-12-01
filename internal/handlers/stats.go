package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"
)

type monthResponse struct {
	Year   int       `json:"year"`
	Totals []float64 `json:"totals"`
}

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println("ошибка json:", err)
	}
}

func (h *Handler) StatsPage(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, "stats", PageData{Title: "Статистика"})
}

func (h *Handler) StatsByCategory(w http.ResponseWriter, r *http.Request) {
	filter, err := parseFilter(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	stats, err := h.repo.SumByCategory(getUserID(r), filter.From, filter.To)
	if err != nil {
		h.serverError(w, err)
		return
	}
	writeJSON(w, stats)
}

func (h *Handler) StatsByMonth(w http.ResponseWriter, r *http.Request) {
	year := time.Now().Year()
	yearStr := r.URL.Query().Get("year")
	if yearStr != "" {
		y, err := strconv.Atoi(yearStr)
		if err != nil || y < 2000 || y > 2100 {
			http.Error(w, "Некорректный год", http.StatusBadRequest)
			return
		}
		year = y
	}

	stats, err := h.repo.SumByMonth(getUserID(r), year)
	if err != nil {
		h.serverError(w, err)
		return
	}

	totals := make([]float64, 12)
	for _, s := range stats {
		if s.Month >= 1 && s.Month <= 12 {
			totals[s.Month-1] = s.Total
		}
	}
	writeJSON(w, monthResponse{Year: year, Totals: totals})
}
