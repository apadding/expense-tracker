package filemanager

import "os"

func (f *FileManager) WriteFile(data []byte) error {
	return os.WriteFile(f.file, data, 0644)
}

func (f *FileManager) ReadFile() ([]byte, error) {
	return os.ReadFile(f.file)
}

func (fm *FileManager) WriteFileAtomic(data []byte) error {
	tmp := fm.file + ".tmp"

	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}

	return os.Rename(tmp, fm.file)
}
