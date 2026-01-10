package cli

import (
	"context"
	"fmt"

	"github.com/appading/expense-tracker/internal/config"
	"github.com/appading/expense-tracker/internal/filemanager"
	"github.com/appading/expense-tracker/internal/store"
	"github.com/spf13/cobra"
)

var deleteBudgetCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a budget",
	Long:  `Delete a budget by its ID.`,
	RunE:  deleteBudget,
}

func init() {
	budgetCmd.AddCommand(deleteBudgetCmd)
	deleteBudgetCmd.Flags().String("id", "", "ID of the budget to delete")
	deleteBudgetCmd.MarkFlagRequired("id")
}

func deleteBudget(cmd *cobra.Command, args []string) error {
	id, _ := cmd.Flags().GetString("id")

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

	if err := gstore.BudgetStore.Delete(context.Background(), id); err != nil {
		return fmt.Errorf("failed to delete budget: %w", err)
	}

	fmt.Println("Budget deleted successfully")
	return nil
}
