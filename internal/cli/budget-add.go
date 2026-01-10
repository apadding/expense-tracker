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

var addBudgetCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new budget",
	Long:  `Add a new budget with a specific amount for a month.`,
	RunE:  addBudget,
}

func init() {
	budgetCmd.AddCommand(addBudgetCmd)
	addBudgetCmd.Flags().Float64P("amount", "a", 0, "Amount of the budget")
	addBudgetCmd.Flags().IntP("month", "m", int(time.Now().Month()), "Month for the budget (1-12)")
	addBudgetCmd.MarkFlagRequired("amount")
}

func addBudget(cmd *cobra.Command, args []string) error {
	amount, _ := cmd.Flags().GetFloat64("amount")
	month, _ := cmd.Flags().GetInt("month")

	cfg, err := config.InitConfig()
	if err != nil {
		return fmt.Errorf("failed to init config: %w", err)
	}
	fm, err := filemanager.InitFileManger(cfg.CurrentFileStore, "{}")
	if err != nil {
		return fmt.Errorf("failed to init file manager: %w", err)
	}
	gstore, err := store.InitStore(fm)
	if err != nil {
		return fmt.Errorf("failed to init store: %w", err)
	}

	budgets, err := gstore.BudgetStore.ReadAll(context.Background())
	if err != nil {
		return fmt.Errorf("failed to read budgets: %w", err)
	}

	for _, b := range budgets {
		if b.Month.Month() == time.Month(month) && b.Month.Year() == time.Now().Year() {
			return fmt.Errorf("budget for %s %d already exists", time.Month(month).String(), time.Now().Year())
		}
	}

	budget := &expenses.Budget{
		ID:     uuid.New().String(),
		Month:  time.Date(time.Now().Year(), time.Month(month), 1, 0, 0, 0, 0, time.UTC),
		Amount: int64(amount * 100),
		Status: expenses.StatusActive,
	}

	if err := gstore.BudgetStore.Create(context.Background(), budget); err != nil {
		return fmt.Errorf("failed to add budget: %w", err)
	}

	fmt.Printf("Budget added successfully (ID: %s)\n", budget.ID)
	return nil
}
