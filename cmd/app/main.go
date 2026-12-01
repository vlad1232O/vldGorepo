package main

import (
	"log"
	"net/http"

	"vldGorepo/internal/database"
	"vldGorepo/internal/handlers"
	"vldGorepo/internal/repository"
)

func main() {
	db, err := database.Open("expenses.db")
	if err != nil {
		log.Fatal("не удалось открыть базу данных: ", err)
	}
	defer db.Close()

	repo := repository.NewExpenseRepository(db)
	categories := repository.NewCategoryRepository(db)
	users := repository.NewUserRepository(db)
	sessions := repository.NewSessionRepository(db)
	h := handlers.New(repo, categories, users, sessions)

	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.StripPrefix("/static/",
		http.FileServer(http.Dir("web/static"))))

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
	})

	mux.HandleFunc("GET /register", h.RegisterForm)
	mux.HandleFunc("POST /register", h.Register)
	mux.HandleFunc("GET /login", h.LoginForm)
	mux.HandleFunc("POST /login", h.Login)
	mux.HandleFunc("POST /logout", h.Logout)

	mux.HandleFunc("GET /stats", h.RequireAuth(h.StatsPage))
	mux.HandleFunc("GET /api/stats/by-category", h.RequireAuth(h.StatsByCategory))
	mux.HandleFunc("GET /api/stats/by-month", h.RequireAuth(h.StatsByMonth))

	mux.HandleFunc("GET /expenses", h.RequireAuth(h.List))
	mux.HandleFunc("GET /expenses/new", h.RequireAuth(h.NewForm))
	mux.HandleFunc("POST /expenses", h.RequireAuth(h.Create))
	mux.HandleFunc("GET /expenses/{id}/edit", h.RequireAuth(h.EditForm))
	mux.HandleFunc("POST /expenses/{id}/update", h.RequireAuth(h.Update))
	mux.HandleFunc("POST /expenses/{id}/delete", h.RequireAuth(h.Delete))

	log.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
