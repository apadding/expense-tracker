package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/appading/expense-tracker/internal/config"
	"github.com/appading/expense-tracker/internal/expenses"
	"github.com/appading/expense-tracker/internal/filemanager"
	"github.com/appading/expense-tracker/internal/store"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all expenses",
	Long:  `List all expenses in a table.`,
	RunE:  listExpenses,
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().String("budget", "", "Budget ID to filter by")
	listCmd.Flags().String("category", "", "Category to filter by")
	listCmd.Flags().String("start-date", "", "Start date to filter by (YYYY-MM-DD)")
	listCmd.Flags().String("end-date", "", "End date to filter by (YYYY-MM-DD)")
}

func listExpenses(cmd *cobra.Command, args []string) error {
	budgetID, _ := cmd.Flags().GetString("budget")
	category, _ := cmd.Flags().GetString("category")
	startDateStr, _ := cmd.Flags().GetString("start-date")
	endDateStr, _ := cmd.Flags().GetString("end-date")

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

	expensesData, err := gstore.ExpenseStore.ReadAll(context.Background())
	if err != nil {
		return fmt.Errorf("failed to list expenses: %w", err)
	}

	if budgetID != "" {
		var filteredExpenses []expenses.Expense
		for _, expense := range expensesData {
			if expense.BudgetID == budgetID {
				filteredExpenses = append(filteredExpenses, expense)
			}
		}
		expensesData = filteredExpenses
	}

	if category != "" {
		var filteredExpenses []expenses.Expense
		for _, expense := range expensesData {
			if string(expense.Category) == category {
				filteredExpenses = append(filteredExpenses, expense)
			}
		}
		expensesData = filteredExpenses
	}

	if startDateStr != "" {
		startDate, err := time.Parse("2006-01-02", startDateStr)
		if err != nil {
			return fmt.Errorf("invalid start date format: %w", err)
		}
		var filteredExpenses []expenses.Expense
		for _, expense := range expensesData {
			if expense.CreatedAt.After(startDate) || expense.CreatedAt.Equal(startDate) {
				filteredExpenses = append(filteredExpenses, expense)
			}
		}
		expensesData = filteredExpenses
	}

	if endDateStr != "" {
		endDate, err := time.Parse("2006-01-02", endDateStr)
		if err != nil {
			return fmt.Errorf("invalid end date format: %w", err)
		}
		var filteredExpenses []expenses.Expense
		for _, expense := range expensesData {
			if expense.CreatedAt.Before(endDate) || expense.CreatedAt.Equal(endDate) {
				filteredExpenses = append(filteredExpenses, expense)
			}
		}
		expensesData = filteredExpenses
	}

	t := table.NewWriter()
	t.SetOutputMirror(cmd.OutOrStdout())
	t.AppendHeader(table.Row{"ID", "Date", "Description", "Amount", "Category"})
	for _, expense := range expensesData {
		t.AppendRow(table.Row{expense.ID, expense.CreatedAt.Format("2006-01-02"), expense.Description, float64(expense.Amount) / 100, expense.Category})
	}
	t.Render()
	return nil
}