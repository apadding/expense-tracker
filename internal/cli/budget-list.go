package cli

import (
	"context"
	"fmt"
	"github.com/appading/expense-tracker/internal/config"
	"github.com/appading/expense-tracker/internal/expenses"
	"github.com/appading/expense-tracker/internal/filemanager"
	"github.com/appading/expense-tracker/internal/store"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
)

var listBudgetsCmd = &cobra.Command{
	Use:   "list",
	Short: "List all budgets",
	Long:  `List all budgets and their details.`,
	RunE:  listBudgets,
}

func init() {
	budgetCmd.AddCommand(listBudgetsCmd)
	listBudgetsCmd.Flags().IntP("month", "m", 0, "Month to filter by (1-12)")
	listBudgetsCmd.Flags().IntP("year", "y", 0, "Year to filter by")
	listBudgetsCmd.Flags().Bool("show-expenses", false, "Show expenses for each budget")
}

func listBudgets(cmd *cobra.Command, args []string) error {
	month, _ := cmd.Flags().GetInt("month")
	year, _ := cmd.Flags().GetInt("year")
	showExpenses, _ := cmd.Flags().GetBool("show-expenses")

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
		return fmt.Errorf("failed to list budgets: %w", err)
	}

	if month != 0 {
		var filteredBudgets []expenses.Budget
		for _, budget := range budgets {
			if int(budget.Month.Month()) == month {
				filteredBudgets = append(filteredBudgets, budget)
			}
		}
		budgets = filteredBudgets
	}

	if year != 0 {
		var filteredBudgets []expenses.Budget
		for _, budget := range budgets {
			if budget.Month.Year() == year {
				filteredBudgets = append(filteredBudgets, budget)
			}
		}
		budgets = filteredBudgets
	}

	t := table.NewWriter()
	t.SetOutputMirror(cmd.OutOrStdout())
	t.AppendHeader(table.Row{"ID", "Month", "Amount", "Status"})
	for _, budget := range budgets {
		t.AppendRow(table.Row{budget.ID, budget.Month.Format("January 2006"), float64(budget.Amount) / 100, budget.Status})
	}
	t.Render()

	if showExpenses {
		allExpenses, err := gstore.ExpenseStore.ReadAll(context.Background())
		if err != nil {
			return fmt.Errorf("failed to read all expenses: %w", err)
		}

		for _, budget := range budgets {
			fmt.Printf("\nExpenses for budget %s (%s):\n", budget.ID, budget.Month.Format("January 2006"))
			t := table.NewWriter()
			t.SetOutputMirror(cmd.OutOrStdout())
			t.AppendHeader(table.Row{"ID", "Date", "Description", "Amount", "Category"})
			for _, expense := range allExpenses {
				if expense.BudgetID == budget.ID {
					t.AppendRow(table.Row{expense.ID, expense.CreatedAt.Format("2006-01-02"), expense.Description, float64(expense.Amount) / 100, expense.Category})
				}
			}
			t.Render()
		}
	}

	return nil
}
