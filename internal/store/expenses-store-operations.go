package store

import (
	"context"

	"github.com/appading/expense-tracker/internal/expenses"
)

func (fs *ExpenseStore) Create(ctx context.Context, expense *expenses.Expense) error {
	if expense.ID == "" {
		return ErrInvalidID
	}

	fs.mu.Lock()
	defer fs.mu.Unlock()

	for _, e := range fs.data.Expenses {
		if e.ID == expense.ID {
			return ErrAlreadyExists
		}
	}

	fs.data.Expenses = append(fs.data.Expenses, *expense)

	if err := fs.persist(); err != nil {
		return ErrPersistence
	}

	return nil
}

func (fs *ExpenseStore) Read(ctx context.Context, id string) (*expenses.Expense, error) {
	if id == "" {
		return nil, ErrInvalidID
	}

	fs.mu.RLock()
	defer fs.mu.RUnlock()

	for _, e := range fs.data.Expenses {
		if e.ID == id {
			copy := e
			return &copy, nil
		}
	}

	return nil, ErrNotFound
}

func (fs *ExpenseStore) ReadAll(ctx context.Context) ([]expenses.Expense, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	expensesCopy := make([]expenses.Expense, len(fs.data.Expenses))
	copy(expensesCopy, fs.data.Expenses)

	return expensesCopy, nil
}

func (fs *ExpenseStore) Update(ctx context.Context, expense *expenses.Expense) error {
	if expense.ID == "" {
		return ErrInvalidID
	}

	fs.mu.Lock()
	defer fs.mu.Unlock()

	for i, e := range fs.data.Expenses {
		if e.ID == expense.ID {
			fs.data.Expenses[i] = *expense
			if err := fs.persist(); err != nil {
				return ErrPersistence
			}
			return nil
		}
	}

	return ErrNotFound
}

func (fs *ExpenseStore) Delete(ctx context.Context, id string) error {
	if id == "" {
		return ErrInvalidID
	}

	fs.mu.Lock()
	defer fs.mu.Unlock()

	for i, e := range fs.data.Expenses {
		if e.ID == id {
			fs.data.Expenses = append(
				fs.data.Expenses[:i],
				fs.data.Expenses[i+1:]...,
			)

			if err := fs.persist(); err != nil {
				return ErrPersistence
			}
			return nil
		}
	}

	return ErrNotFound
}
