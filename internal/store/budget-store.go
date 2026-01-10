package store

import (
	"encoding/json"
	"sync"

	"github.com/appading/expense-tracker/internal/filemanager"
)

type BudgetStore struct {
	filemanager *filemanager.FileManager
	data        *State
	mu          *sync.RWMutex
}

func (fs *BudgetStore) persist() error {
	data, err := json.MarshalIndent(fs.data, "", "  ")
	if err != nil {
		return err
	}

	return fs.filemanager.WriteFileAtomic(data)
}

func InitBudgetStore(mu *sync.RWMutex, filemanager *filemanager.FileManager, data *State) *BudgetStore {
	budgetStore := &BudgetStore{
		filemanager: filemanager,
		data:        data,
		mu:          mu,
	}

	return budgetStore
}
