package models

type Category struct {
	ID   int64
	Name string
}

type Filter struct {
	CategoryID int64
	From       string
	To         string
}

type CategoryStat struct {
	Name  string  `json:"name"`
	Total float64 `json:"total"`
}

type MonthStat struct {
	Month int
	Total float64
}

type User struct {
	ID           int64
	Email        string
	PasswordHash string
}
