package file_manager

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/Ebon2/cipher/internal/vault"
)

var _ vault.FileManager = (*FileManager)(nil)

type FileManager struct{
	fileType string
}

// FilePath implements [vault.FileManager].
func (j *FileManager) FilePath(path string, name string) string {
	return filepath.Join(path, name + j.fileType)
}

// OpenFile implements [vault.FileManager].
func (j *FileManager) OpenFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// SaveFile implements [vault.FileManager].
func (j *FileManager) SaveFile(path string, val any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	data, err := json.Marshal(val)
	if err != nil {
		return err
	}

	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0600); err != nil {
		return err
	}

	return os.Rename(tmpPath, path)

}
