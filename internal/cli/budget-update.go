package cli

import (
	"context"
	"fmt"

	"github.com/appading/expense-tracker/internal/config"
	"github.com/appading/expense-tracker/internal/filemanager"
	"github.com/appading/expense-tracker/internal/store"
	"github.com/spf13/cobra"
)

var updateBudgetCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a budget",
	Long:  `Update a budget by its ID.`,
	RunE:  updateBudget,
}

func init() {
	budgetCmd.AddCommand(updateBudgetCmd)
	updateBudgetCmd.Flags().String("id", "", "ID of the budget to update")
	updateBudgetCmd.Flags().Float64("amount", 0, "New amount for the budget")
	updateBudgetCmd.MarkFlagRequired("id")
}

func updateBudget(cmd *cobra.Command, args []string) error {
	id, _ := cmd.Flags().GetString("id")
	amount, _ := cmd.Flags().GetFloat64("amount")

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

	budget, err := gstore.BudgetStore.Read(context.Background(), id)
	if err != nil {
		return fmt.Errorf("failed to get budget: %w", err)
	}

	if amount != 0 {
		budget.Amount = int64(amount * 100)
	}

	if err := gstore.BudgetStore.Update(context.Background(), budget); err != nil {
		return fmt.Errorf("failed to update budget: %w", err)
	}

	fmt.Println("Budget updated successfully")
	return nil
}
