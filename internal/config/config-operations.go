package config

import (
	"fmt"
)

func (c *Config) AddStore(storeName string) error {
	for _, s := range c.FilesStores {
		if s == storeName {
			return fmt.Errorf("store '%s' already exists", storeName)
		}
	}
	c.FilesStores = append(c.FilesStores, storeName)
	return c.Save()
}

func (c *Config) SetCurrentStore(storeName string) error {
	for _, s := range c.FilesStores {
		if s == storeName {
			c.CurrentFileStore = storeName
			return c.Save()
		}
	}
	return fmt.Errorf("store '%s' not found", storeName)
}