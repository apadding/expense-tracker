package cli

import (
	"fmt"

	"github.com/appading/expense-tracker/internal/config"
	"github.com/appading/expense-tracker/internal/store"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration",
	Long:  `Manage configuration, including getting and setting values.`,
}

var configKeys = &cobra.Command{
	Use:   "list",
	Short: "List all configuration keys",
	Long:  "List all configuration keys that can be changed or viewed",
	RunE:  listConfigKeys,
}

var getConfigCmd = &cobra.Command{
	Use:   "get",
	Short: "Get a configuration value",
	Long:  `Get a configuration value by its key.`,
	RunE:  getConfig,
}

var setConfigCmd = &cobra.Command{
	Use:   "set",
	Short: "Set a configuration value",
	Long:  `Set a configuration value by its key.`,
	RunE:  setConfig,
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(getConfigCmd)
	configCmd.AddCommand(setConfigCmd)
	configCmd.AddCommand(configKeys)

	getConfigCmd.Flags().String("key", "", "Key of the configuration value to get")
	setConfigCmd.Flags().String("key", "", "Key of the configuration value to set")
	setConfigCmd.Flags().String("value", "", "Value to set")

	getConfigCmd.MarkFlagRequired("key")
	setConfigCmd.MarkFlagRequired("key")
	setConfigCmd.MarkFlagRequired("value")

}

func listConfigKeys(cmd *cobra.Command, args []string) error {
	fmt.Println("Configuration keys:")
	fmt.Print([]string{"store-type", "current-file-store"})

	return nil
}

func getConfig(cmd *cobra.Command, args []string) error {
	key, _ := cmd.Flags().GetString("key")

	cfg, err := config.InitConfig()
	if err != nil {
		return fmt.Errorf("failed to init config: %w", err)
	}

	switch key {
	case "store-type":
		fmt.Println(cfg.StoreType)
	case "current-file-store":
		fmt.Println(cfg.CurrentFileStore)
	default:
		return fmt.Errorf("unknown config key: %s", key)
	}

	return nil
}

func setConfig(cmd *cobra.Command, args []string) error {
	key, _ := cmd.Flags().GetString("key")
	value, _ := cmd.Flags().GetString("value")

	cfg, err := config.InitConfig()
	if err != nil {
		return fmt.Errorf("failed to init config: %w", err)
	}

	switch key {
	case "store-type":
		cfg.StoreType = store.StoreTypes(value)
	case "current-file-store":
		cfg.CurrentFileStore = value
	default:
		return fmt.Errorf("unknown config key: %s", key)
	}

	if err := cfg.Save(); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Println("Config updated successfully")
	return nil
}
