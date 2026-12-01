package repository

import (
	"strconv"

	"vldGorepo/internal/models"
)

func (r *ExpenseRepository) SumByCategory(userID int64, from, to string) ([]models.CategoryStat, error) {
	query := `SELECT c.name, ROUND(SUM(e.amount), 2) AS total
		FROM expenses e
		JOIN categories c ON c.id = e.category_id
		WHERE e.user_id = ?`
	args := []any{userID}

	if from != "" {
		query += " AND e.date >= ?"
		args = append(args, from)
	}
	if to != "" {
		query += " AND e.date <= ?"
		args = append(args, to)
	}
	query += " GROUP BY c.id, c.name ORDER BY total DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []models.CategoryStat{}
	for rows.Next() {
		var s models.CategoryStat
		if err := rows.Scan(&s.Name, &s.Total); err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	return result, rows.Err()
}

func (r *ExpenseRepository) SumByMonth(userID int64, year int) ([]models.MonthStat, error) {
	rows, err := r.db.Query(
		`SELECT CAST(strftime('%m', date) AS INTEGER) AS month, ROUND(SUM(amount), 2)
		FROM expenses
		WHERE user_id = ? AND strftime('%Y', date) = ?
		GROUP BY month
		ORDER BY month`,
		userID, strconv.Itoa(year),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []models.MonthStat{}
	for rows.Next() {
		var s models.MonthStat
		if err := rows.Scan(&s.Month, &s.Total); err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	return result, rows.Err()
}
