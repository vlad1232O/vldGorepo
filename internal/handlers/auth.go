package handlers

import (
	"errors"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"vldGorepo/internal/repository"
)

func (h *Handler) RegisterForm(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, "register", PageData{Title: "Регистрация"})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Некорректный запрос", http.StatusBadRequest)
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")

	if !strings.Contains(email, "@") {
		h.render(w, r, "register", PageData{Title: "Регистрация", Error: "Введите корректный email"})
		return
	}
	if len(password) < 6 {
		h.render(w, r, "register", PageData{Title: "Регистрация", Error: "Пароль должен быть не короче 6 символов"})
		return
	}
	if len(password) > 72 {
		h.render(w, r, "register", PageData{Title: "Регистрация", Error: "Пароль слишком длинный"})
		return
	}

	_, err := h.users.GetByEmail(email)
	if err == nil {
		h.render(w, r, "register", PageData{Title: "Регистрация", Error: "Пользователь с таким email уже есть"})
		return
	}
	if !errors.Is(err, repository.ErrUserNotFound) {
		h.serverError(w, err)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		h.serverError(w, err)
		return
	}
	if _, err := h.users.Create(email, string(hash)); err != nil {
		h.serverError(w, err)
		return
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *Handler) LoginForm(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, "login", PageData{Title: "Вход"})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Некорректный запрос", http.StatusBadRequest)
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")

	user, err := h.users.GetByEmail(email)
	if errors.Is(err, repository.ErrUserNotFound) {
		h.render(w, r, "login", PageData{Title: "Вход", Error: "Неверный email или пароль"})
		return
	}
	if err != nil {
		h.serverError(w, err)
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		h.render(w, r, "login", PageData{Title: "Вход", Error: "Неверный email или пароль"})
		return
	}

	sessionID, expires, err := h.sessions.Create(user.ID)
	if err != nil {
		h.serverError(w, err)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
	})
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		h.sessions.Delete(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:   "session_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
