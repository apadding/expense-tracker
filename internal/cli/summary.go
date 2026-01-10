package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/appading/expense-tracker/internal/config"
	"github.com/appading/expense-tracker/internal/filemanager"
	"github.com/appading/expense-tracker/internal/store"
	"github.com/spf13/cobra"
)

var summaryCmd = &cobra.Command{
	Use:   "summary",
	Short: "Summarize expenses",
	Long:  `Summarize expenses and display the total amount.`,
	RunE:  summarizeExpenses,
}

func init() {
	rootCmd.AddCommand(summaryCmd)
	summaryCmd.Flags().IntP("month", "m", 0, "Filter by month (1-12)")
}

func summarizeExpenses(cmd *cobra.Command, args []string) error {
	month, _ := cmd.Flags().GetInt("month")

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

	expenses, err := store.ExpenseStore.ReadAll(context.Background())
	if err != nil {
		return fmt.Errorf("failed to list expenses: %w", err)
	}

	var total int64
	for _, expense := range expenses {
		if month != 0 && int(expense.CreatedAt.Month()) != month {
			continue
		}
		total += expense.Amount
	}

	if month != 0 {
		fmt.Printf("Total expenses for %s: $%.2f\n", time.Month(month).String(), float64(total)/100)
	} else {
		fmt.Printf("Total expenses: $%.2f\n", float64(total)/100)
	}

	return nil
}
