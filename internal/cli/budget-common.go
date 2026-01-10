package cli

import (
	"github.com/spf13/cobra"
)

var budgetCmd = &cobra.Command{
	Use:   "budget",
	Short: "Manage budgets",
	Long:  `Manage budgets, including adding, listing, and assigning expenses to them.`,
}

func init() {
	rootCmd.AddCommand(budgetCmd)
}
