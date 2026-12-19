package expenses

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type Repository interface {
	ListExpenses(ctx context.Context) ([]Expense, error)
	CreateExpense(expense ExpenseInput) error
}

type PostgresRepository struct {
	conn *pgx.Conn
}

func NewPostgresRepository(conn *pgx.Conn) Repository {
	return PostgresRepository{
		conn,
	}
}

func (r PostgresRepository) ListExpenses(ctx context.Context) ([]Expense, error) {
	rows, err := r.conn.Query(context.Background(), "SELECT id, name, amount FROM expenses")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var expenses []Expense
	for rows.Next() {
		var expense Expense
		if err := rows.Scan(&expense.ID, &expense.Name, &expense.Amount); err != nil {
			return nil, err
		}
		expenses = append(expenses, expense)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return expenses, nil
}

func (r PostgresRepository) CreateExpense(expense ExpenseInput) error {
	_, err := r.conn.Exec(
		context.Background(),
		"INSERT INTO expenses (name, amount) VALUES ($1, $2)",
		expense.Name, expense.Amount,
	)
	if err != nil {
		return err
	}
	return nil
}
