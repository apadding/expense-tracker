package store

import (
	"context"

	"github.com/appading/expense-tracker/internal/expenses"
)

func (fs *BudgetStore) Create(ctx context.Context, budget *expenses.Budget) error {
	if budget.ID == "" {
		return ErrInvalidID
	}

	fs.mu.Lock()
	defer fs.mu.Unlock()

	for _, e := range fs.data.Budgets {
		if e.ID == budget.ID {
			return ErrAlreadyExists
		}
	}

	fs.data.Budgets = append(fs.data.Budgets, *budget)

	if err := fs.persist(); err != nil {
		return ErrPersistence
	}

	return nil
}

func (fs *BudgetStore) Read(ctx context.Context, id string) (*expenses.Budget, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	for _, budget := range fs.data.Budgets {
		if budget.ID == id {
			b := budget
			return &b, nil
		}
	}

	return nil, ErrNotFound
}

func (fs *BudgetStore) ReadAll(ctx context.Context) ([]expenses.Budget, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	budgets := make([]expenses.Budget, len(fs.data.Budgets))
	copy(budgets, fs.data.Budgets)

	return budgets, nil
}

func (fs *BudgetStore) Update(ctx context.Context, budget *expenses.Budget) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	for i, b := range fs.data.Budgets {
		if b.ID == budget.ID {
			fs.data.Budgets[i] = *budget
			return fs.persist()
		}
	}

	return ErrNotFound
}

func (fs *BudgetStore) Delete(ctx context.Context, id string) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	for i, b := range fs.data.Budgets {
		if b.ID == id {
			fs.data.Budgets = append(
				fs.data.Budgets[:i],
				fs.data.Budgets[i+1:]...,
			)
			return fs.persist()
		}
	}

	return ErrNotFound
}
