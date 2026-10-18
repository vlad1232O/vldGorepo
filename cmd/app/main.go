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
	h := handlers.New(repo)

	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.StripPrefix("/static/",
		http.FileServer(http.Dir("web/static"))))

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /expenses", h.List)
	mux.HandleFunc("GET /expenses/new", h.NewForm)
	mux.HandleFunc("POST /expenses", h.Create)
	mux.HandleFunc("GET /expenses/{id}/edit", h.EditForm)
	mux.HandleFunc("POST /expenses/{id}/update", h.Update)
	mux.HandleFunc("POST /expenses/{id}/delete", h.Delete)

	log.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
