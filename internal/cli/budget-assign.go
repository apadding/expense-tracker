package cli

import (
	"context"
	"fmt"

	"github.com/appading/expense-tracker/internal/config"
	"github.com/appading/expense-tracker/internal/filemanager"
	"github.com/appading/expense-tracker/internal/store"
	"github.com/spf13/cobra"
)

var assignExpenseCmd = &cobra.Command{
	Use:   "assign",
	Short: "Assign an expense to a budget",
	Long:  `Assign an expense to a budget using the expense and budget IDs.`,
	RunE:  assignExpenseToBudget,
}

func init() {
	budgetCmd.AddCommand(assignExpenseCmd)
	assignExpenseCmd.Flags().String("expense-id", "", "ID of the expense to assign")
	assignExpenseCmd.Flags().String("budget-id", "", "ID of the budget to assign to")
	assignExpenseCmd.MarkFlagRequired("expense-id")
	assignExpenseCmd.MarkFlagRequired("budget-id")
}

func assignExpenseToBudget(cmd *cobra.Command, args []string) error {
	expenseID, _ := cmd.Flags().GetString("expense-id")
	budgetID, _ := cmd.Flags().GetString("budget-id")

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

	expense, err := store.ExpenseStore.Read(context.Background(), expenseID)
	if err != nil {
		return fmt.Errorf("failed to get expense: %w", err)
	}

	budget, err := store.BudgetStore.Read(context.Background(), budgetID)
	if err != nil {
		return fmt.Errorf("failed to get budget: %w", err)
	}

	expense.BudgetID = budget.ID
	if err := store.ExpenseStore.Update(context.Background(), expense); err != nil {
		return fmt.Errorf("failed to assign expense to budget: %w", err)
	}

	fmt.Printf("Expense %s assigned to budget %s successfully\n", expenseID, budgetID)
	return nil
}
