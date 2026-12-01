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
	Title      string
	Expenses   []models.Expense
	Expense    models.Expense
	Categories []models.Category
	Filter     models.Filter
	Error      string
	LoggedIn   bool
}

type Handler struct {
	repo       *repository.ExpenseRepository
	categories *repository.CategoryRepository
	users      *repository.UserRepository
	sessions   *repository.SessionRepository
	pages      map[string]*template.Template
}

func New(
	repo *repository.ExpenseRepository,
	categories *repository.CategoryRepository,
	users *repository.UserRepository,
	sessions *repository.SessionRepository,
) *Handler {
	layout := "web/templates/layout.html"
	pages := make(map[string]*template.Template)
	for _, name := range []string{"expenses", "add", "edit", "login", "register", "stats"} {
		pages[name] = template.Must(
			template.ParseFiles(layout, "web/templates/"+name+".html"),
		)
	}
	return &Handler{
		repo:       repo,
		categories: categories,
		users:      users,
		sessions:   sessions,
		pages:      pages,
	}
}

func (h *Handler) render(w http.ResponseWriter, r *http.Request, page string, data PageData) {
	if _, ok := r.Context().Value(userIDKey).(int64); ok {
		data.LoggedIn = true
	}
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

func parseFilter(r *http.Request) (models.Filter, error) {
	var f models.Filter
	query := r.URL.Query()

	categoryStr := query.Get("category")
	if categoryStr != "" {
		id, err := strconv.ParseInt(categoryStr, 10, 64)
		if err != nil || id <= 0 {
			return f, errors.New("Некорректная категория")
		}
		f.CategoryID = id
	}

	f.From = query.Get("from")
	if f.From != "" {
		if _, err := time.Parse("2006-01-02", f.From); err != nil {
			return f, errors.New("Некорректная дата начала")
		}
	}

	f.To = query.Get("to")
	if f.To != "" {
		if _, err := time.Parse("2006-01-02", f.To); err != nil {
			return f, errors.New("Некорректная дата конца")
		}
	}

	return f, nil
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

	categoryID, err := strconv.ParseInt(r.FormValue("category_id"), 10, 64)
	if err != nil || categoryID <= 0 {
		return e, errors.New("Выберите категорию")
	}

	e.Amount = amount
	e.Description = description
	e.Date = date
	e.CategoryID = categoryID
	return e, nil
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)

	filter, err := parseFilter(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	expenses, err := h.repo.GetAll(userID, filter)
	if err != nil {
		h.serverError(w, err)
		return
	}

	categories, err := h.categories.GetAll()
	if err != nil {
		h.serverError(w, err)
		return
	}

	h.render(w, r, "expenses", PageData{
		Title:      "Список трат",
		Expenses:   expenses,
		Categories: categories,
		Filter:     filter,
	})
}

func (h *Handler) NewForm(w http.ResponseWriter, r *http.Request) {
	categories, err := h.categories.GetAll()
	if err != nil {
		h.serverError(w, err)
		return
	}
	h.render(w, r, "add", PageData{Title: "Добавить трату", Categories: categories})
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	e, err := parseExpenseForm(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	e.UserID = getUserID(r)

	exists, err := h.categories.Exists(e.CategoryID)
	if err != nil {
		h.serverError(w, err)
		return
	}
	if !exists {
		http.Error(w, "Такой категории нет", http.StatusBadRequest)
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
	e, err := h.repo.GetByID(id, getUserID(r))
	if errors.Is(err, repository.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		h.serverError(w, err)
		return
	}

	categories, err := h.categories.GetAll()
	if err != nil {
		h.serverError(w, err)
		return
	}

	h.render(w, r, "edit", PageData{
		Title:      "Редактирование траты",
		Expense:    e,
		Categories: categories,
	})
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
	e.UserID = getUserID(r)

	exists, err := h.categories.Exists(e.CategoryID)
	if err != nil {
		h.serverError(w, err)
		return
	}
	if !exists {
		http.Error(w, "Такой категории нет", http.StatusBadRequest)
		return
	}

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
	err = h.repo.Delete(id, getUserID(r))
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
