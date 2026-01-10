package filemanager

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type FileManager struct {
	file string
}

func (f *FileManager) getFilePath(fileName string) (string, error) {
	if len(strings.TrimSpace(fileName)) == 0 {
		return "", fmt.Errorf("filename is not provided")
	}

	confiDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("Failed to load user config director: %v", err)
	}

	appConfigDir := filepath.Join(confiDir, "expenses-tracker")
	if err := os.MkdirAll(appConfigDir, 0755); err != nil {
		return "", fmt.Errorf("Failed to create app config directory: %v", err)
	}

	return filepath.Join(appConfigDir, fileName), nil
}

func (f *FileManager) ensureFileExists(fileName string, initialContent string) (string, error) {
	file, err := f.getFilePath(fileName)

	if err != nil {
		return "", fmt.Errorf("Failed to load file: %v", err)
	}

	_, err = os.Stat(file)

	if os.IsNotExist(err) {
		if err := os.WriteFile(file, []byte(initialContent), 0644); err != nil {
			return "", fmt.Errorf("Failed to create file: %v", err)
		}
	}

	return file, nil
}

func InitFileManger(fileName string, initialContent string) (*FileManager, error) {
	fileManger := &FileManager{}
	file, err := fileManger.ensureFileExists(fileName, initialContent)

	if err != nil {
		return nil, err
	}

	fileManger.file = file

	return fileManger, nil
}

func (f *FileManager) GetFile() string {
	return f.file
}
