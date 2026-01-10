package cli

import (
	"context"
	"fmt"

	"github.com/appading/expense-tracker/internal/config"
	"github.com/appading/expense-tracker/internal/filemanager"
	"github.com/appading/expense-tracker/internal/store"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete an expense",
	Long:  `Delete an expense by its ID.`,
	RunE:  deleteExpense,
}

func init() {
	rootCmd.AddCommand(deleteCmd)
	deleteCmd.Flags().String("id", "", "ID of the expense to delete")
	deleteCmd.MarkFlagRequired("id")
}

func deleteExpense(cmd *cobra.Command, args []string) error {
	id, _ := cmd.Flags().GetString("id")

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

	if err := store.ExpenseStore.Delete(context.Background(), id); err != nil {
		return fmt.Errorf("failed to delete expense: %w", err)
	}

	fmt.Println("Expense deleted successfully")
	return nil
}
