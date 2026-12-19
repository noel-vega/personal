package expenses

import "uuid"

type Expense struct {
	ID     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Amount int       `json:"amount"`
}

type ExpenseInput struct {
	Name   string `json:"name"`
	Amount int    `json:"amount"`
}
