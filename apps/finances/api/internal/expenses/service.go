package expenses

import (
	"context"
	"fmt"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{
		repository,
	}
}

func (s Service) ListExpenses(ctx context.Context) ([]Expense, error) {
	expenses, err := s.repository.ListExpenses(ctx)
	if err != nil {
		return nil, err
	}
	return expenses, nil
}

func (s Service) CreateExpense(expense ExpenseInput) error {
	fmt.Println("Creating expense:", expense) // Debugging line
	return s.repository.CreateExpense(expense)
}
