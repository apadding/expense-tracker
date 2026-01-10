package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "expense-tracker",
	Short: "Expense tracker is a CLI tool to manage your expenses and budgets.",
	Long: `Expense tracker is a CLI tool to manage your expenses and budgets.
You can add, list, summary and delete expenses. You can also create budgets and attach expenses to them.`,
}

func Run() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "error while executing your command: '%s'", err)
		os.Exit(1)
	}
}
