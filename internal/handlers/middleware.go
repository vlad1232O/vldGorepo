package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"vldGorepo/internal/repository"
)

type contextKey string

const userIDKey contextKey = "userID"

func getUserID(r *http.Request) int64 {
	id, _ := r.Context().Value(userIDKey).(int64)
	return id
}

func unauthorized(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		http.Error(w, "Требуется вход", http.StatusUnauthorized)
		return
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *Handler) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")
		if err != nil {
			unauthorized(w, r)
			return
		}

		userID, err := h.sessions.GetUserID(cookie.Value)
		if errors.Is(err, repository.ErrSessionNotFound) {
			unauthorized(w, r)
			return
		}
		if err != nil {
			h.serverError(w, err)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next(w, r.WithContext(ctx))
	}
}
