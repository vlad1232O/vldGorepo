package handlers

import (
	"errors"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"vldGorepo/internal/models"
	"vldGorepo/internal/repository"
)

type PageData struct {
	Title    string
	Expenses []models.Expense
	Expense  models.Expense
}

type Handler struct {
	repo  *repository.ExpenseRepository
	pages map[string]*template.Template
}

func New(repo *repository.ExpenseRepository) *Handler {
	layout := "web/templates/layout.html"
	pages := make(map[string]*template.Template)
	for _, name := range []string{"expenses", "add", "edit"} {
		pages[name] = template.Must(
			template.ParseFiles(layout, "web/templates/"+name+".html"),
		)
	}
	return &Handler{repo: repo, pages: pages}
}

func (h *Handler) render(w http.ResponseWriter, page string, data PageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.pages[page].ExecuteTemplate(w, "layout", data); err != nil {
		log.Println("ошибка шаблона:", err)
	}
}

func (h *Handler) serverError(w http.ResponseWriter, err error) {
	log.Println("ошибка:", err)
	http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
}

func parseID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func parseExpenseForm(r *http.Request) (models.Expense, error) {
	var e models.Expense
	if err := r.ParseForm(); err != nil {
		return e, errors.New("Некорректный запрос")
	}

	amount, err := strconv.ParseFloat(r.FormValue("amount"), 64)
	if err != nil || amount <= 0 {
		return e, errors.New("Некорректная сумма")
	}

	description := strings.TrimSpace(r.FormValue("description"))
	if description == "" {
		return e, errors.New("Описание не может быть пустым")
	}

	date, err := time.Parse("2006-01-02", r.FormValue("date"))
	if err != nil {
		return e, errors.New("Некорректная дата")
	}

	e.Amount = amount
	e.Description = description
	e.Date = date
	return e, nil
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	expenses, err := h.repo.GetAll()
	if err != nil {
		h.serverError(w, err)
		return
	}
	h.render(w, "expenses", PageData{Title: "Список трат", Expenses: expenses})
}

func (h *Handler) NewForm(w http.ResponseWriter, r *http.Request) {
	h.render(w, "add", PageData{Title: "Добавить трату"})
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	e, err := parseExpenseForm(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := h.repo.Create(e); err != nil {
		h.serverError(w, err)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (h *Handler) EditForm(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	e, err := h.repo.GetByID(id)
	if errors.Is(err, repository.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		h.serverError(w, err)
		return
	}
	h.render(w, "edit", PageData{Title: "Редактирование траты", Expense: e})
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	e, err := parseExpenseForm(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	e.ID = id

	err = h.repo.Update(e)
	if errors.Is(err, repository.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		h.serverError(w, err)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	err = h.repo.Delete(id)
	if errors.Is(err, repository.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		h.serverError(w, err)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}
