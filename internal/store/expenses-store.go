package store

import (
	"encoding/json"
	"sync"

	"github.com/appading/expense-tracker/internal/filemanager"
)

type ExpenseStore struct {
	filemanager *filemanager.FileManager
	data        *State
	mu          *sync.RWMutex
}

func (fs *ExpenseStore) persist() error {
	data, err := json.MarshalIndent(fs.data, "", "  ")
	if err != nil {
		return err
	}

	return fs.filemanager.WriteFileAtomic(data)
}

func InitExpenseStore(mu *sync.RWMutex, filemanager *filemanager.FileManager, data *State) *ExpenseStore {
	expenseStore := &ExpenseStore{
		filemanager: filemanager,
		data:        data,
		mu:          mu,
	}

	return expenseStore
}
