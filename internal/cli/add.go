package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/appading/expense-tracker/internal/config"
	"github.com/appading/expense-tracker/internal/expenses"
	"github.com/appading/expense-tracker/internal/filemanager"
	"github.com/appading/expense-tracker/internal/store"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new expense",
	Long:  `Add a new expense with a description, amount and category.`,
	RunE:  addExpense,
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().StringP("description", "d", "", "Description of the expense")
	addCmd.Flags().Float64P("amount", "a", 0, "Amount of the expense")
	addCmd.Flags().StringP("category", "c", "", "Category of the expense")
	addCmd.MarkFlagRequired("description")
	addCmd.MarkFlagRequired("amount")
}

func addExpense(cmd *cobra.Command, args []string) error {
	description, _ := cmd.Flags().GetString("description")
	amount, _ := cmd.Flags().GetFloat64("amount")
	category, _ := cmd.Flags().GetString("category")

	if err := validateCategory(category); err != nil {
		return err
	}

	cfg, err := config.InitConfig()
	if err != nil {
		return fmt.Errorf("failed to init config: %w", err)
	}
	fm, err := filemanager.InitFileManger(cfg.CurrentFileStore, "{}")
	if err != nil {
		return fmt.Errorf("failed to init file manager: %w", err)
	}
	store, err := store.InitStore(fm)
	if err != nil {
		return fmt.Errorf("failed to init store: %w", err)
	}

	expense := &expenses.Expense{
		ID:          uuid.New().String(),
		Description: description,
		Amount:      int64(amount * 100), // Store amount in cents
		Category:    expenses.ExpenseCategory(category),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := store.ExpenseStore.Create(context.Background(), expense); err != nil {
		return fmt.Errorf("failed to add expense: %w", err)
	}

	fmt.Printf("Expense added successfully (ID: %s)\n", expense.ID)
	return nil
}

func validateCategory(category string) error {
	if category == "" {
		return nil
	}
	switch expenses.ExpenseCategory(category) {
	case expenses.CategoryFood, expenses.CategoryTransport, expenses.CategoryRent, expenses.CategoryUtilities, expenses.CategoryOther:
		return nil
	default:
		return fmt.Errorf("invalid category: %s", category)
	}
}
