package store

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/appading/expense-tracker/internal/expenses"
	"github.com/appading/expense-tracker/internal/filemanager"
)

// GlobalState represents persisted state of all stores
type State struct {
	Expenses []expenses.Expense `json:"expenses"`
	Budgets  []expenses.Budget  `json:"budgets"`
}

// GlobalStore wraps all domain stores with shared synchronization
type GlobalStore struct {
	ExpenseStore *ExpenseStore
	BudgetStore  *BudgetStore
	mu           *sync.RWMutex
}

// InitStore initializes the global store from a persisted file
func InitStore(fileManager *filemanager.FileManager) (*GlobalStore, error) {
	mu := &sync.RWMutex{}

	// Read persisted state
	data, err := fileManager.ReadFile()
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to read persisted store data: %w", err)
	}

	globalState := State{}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &globalState); err != nil {
			return nil, fmt.Errorf("failed to parse persisted store data: %w", err)
		}
	}

	// Initialize domain stores with the same mutex
	expStore := InitExpenseStore(mu, fileManager, &globalState)
	budgetStore := InitBudgetStore(mu, fileManager, &globalState)

	return &GlobalStore{
		ExpenseStore: expStore,
		BudgetStore:  budgetStore,
		mu:           mu,
	}, nil
}
