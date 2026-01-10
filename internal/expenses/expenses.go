package expenses

import "time"

type ExpenseCategory string
type ExpenseStatus string

const (
	// Budget lifecycle
	StatusPlanned    ExpenseStatus = "planned"
	StatusActive     ExpenseStatus = "active"
	StatusOverBudget ExpenseStatus = "over_budget"
	StatusClosed     ExpenseStatus = "closed"

	// Expense categories
	CategoryFood      ExpenseCategory = "food"
	CategoryTransport ExpenseCategory = "transport"
	CategoryRent      ExpenseCategory = "rent"
	CategoryUtilities ExpenseCategory = "utilities"
	CategoryOther     ExpenseCategory = "other"
)

type Budget struct {
	ID        string        `json:"id"`
	Month     time.Time     `json:"month"`      
	Amount    int64         `json:"amount"`     
	Status    ExpenseStatus `json:"status"`
	Expenses  []Expense     `json:"expenses"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

type Expense struct {
	ID          string          `json:"id"`
	BudgetID    string          `json:"budget_id"`
	Description string          `json:"description"`
	Amount      int64           `json:"amount"` 
	Category    ExpenseCategory `json:"category"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}
