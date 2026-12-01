package repository

import (
	"database/sql"
	"errors"
	"time"

	"vldGorepo/internal/models"
)

const dateLayout = "2006-01-02"

var ErrNotFound = errors.New("трата не найдена")

type ExpenseRepository struct {
	db *sql.DB
}

func NewExpenseRepository(db *sql.DB) *ExpenseRepository {
	return &ExpenseRepository{db: db}
}

func (r *ExpenseRepository) Create(e models.Expense) (int64, error) {
	res, err := r.db.Exec(
		`INSERT INTO expenses (amount, description, date, category_id, user_id) VALUES (?, ?, ?, ?, ?)`,
		e.Amount, e.Description, e.Date.Format(dateLayout), e.CategoryID, e.UserID,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *ExpenseRepository) GetAll(userID int64, f models.Filter) ([]models.Expense, error) {
	query := `SELECT e.id, e.amount, e.description, e.date, e.category_id, c.name
		FROM expenses e
		JOIN categories c ON c.id = e.category_id
		WHERE e.user_id = ?`
	args := []any{userID}

	if f.CategoryID != 0 {
		query += " AND e.category_id = ?"
		args = append(args, f.CategoryID)
	}
	if f.From != "" {
		query += " AND e.date >= ?"
		args = append(args, f.From)
	}
	if f.To != "" {
		query += " AND e.date <= ?"
		args = append(args, f.To)
	}
	query += " ORDER BY e.date DESC, e.id DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Expense
	for rows.Next() {
		var e models.Expense
		var d string
		if err := rows.Scan(&e.ID, &e.Amount, &e.Description, &d, &e.CategoryID, &e.CategoryName); err != nil {
			return nil, err
		}
		if e.Date, err = time.Parse(dateLayout, d); err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

func (r *ExpenseRepository) GetByID(id, userID int64) (models.Expense, error) {
	var e models.Expense
	var d string
	err := r.db.QueryRow(
		`SELECT e.id, e.amount, e.description, e.date, e.category_id, c.name
		FROM expenses e
		JOIN categories c ON c.id = e.category_id
		WHERE e.id = ? AND e.user_id = ?`, id, userID,
	).Scan(&e.ID, &e.Amount, &e.Description, &d, &e.CategoryID, &e.CategoryName)
	if errors.Is(err, sql.ErrNoRows) {
		return e, ErrNotFound
	}
	if err != nil {
		return e, err
	}
	e.Date, err = time.Parse(dateLayout, d)
	return e, err
}

func (r *ExpenseRepository) Update(e models.Expense) error {
	res, err := r.db.Exec(
		`UPDATE expenses SET amount = ?, description = ?, date = ?, category_id = ? WHERE id = ? AND user_id = ?`,
		e.Amount, e.Description, e.Date.Format(dateLayout), e.CategoryID, e.ID, e.UserID,
	)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

func (r *ExpenseRepository) Delete(id, userID int64) error {
	res, err := r.db.Exec(`DELETE FROM expenses WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

func checkAffected(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
