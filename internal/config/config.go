package config

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/appading/expense-tracker/internal/filemanager"
	"github.com/appading/expense-tracker/internal/store"
)

type Config struct {
	ConfigFile        string                   `json:"config_file"`
	StoreType         store.StoreTypes         `json:"store_type"`
	CurrentFileStore  string                   `json:"current_file_store"`
	FilesStores       []string                 `json:"stores"`
	configFileManager *filemanager.FileManager `json:"-"`
}

func defaultConfig(configFile string) *Config {
	return &Config{
		ConfigFile:       configFile,
		StoreType:        store.FileStore,
		CurrentFileStore: "expenses.json",
		FilesStores:      []string{"expenses.json"},
	}
}

func InitConfig() (*Config, error) {
	fm, err := filemanager.InitFileManger("config.json", "")
	if err != nil {
		return nil, fmt.Errorf("failed to init config file manager: %w", err)
	}

	data, err := fm.ReadFile()
	if err != nil {
		if os.IsNotExist(err) {
			cfg := defaultConfig(fm.GetFile())
			cfg.configFileManager = fm
			if err := cfg.Save(); err != nil {
				return nil, fmt.Errorf("failed to save default config: %w", err)
			}
			return cfg, nil
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	if len(data) == 0 {
		cfg := defaultConfig(fm.GetFile())
		cfg.configFileManager = fm
		if err := cfg.Save(); err != nil {
			return nil, fmt.Errorf("failed to save default config: %w", err)
		}
		return cfg, nil
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("invalid config format: %w", err)
	}

	cfg.configFileManager = fm

	return &cfg, nil
}

func (c *Config) Save() error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}
	return c.configFileManager.WriteFileAtomic(data)
}

