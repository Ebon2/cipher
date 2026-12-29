package file_manager

import (
	"os"
	"path/filepath"

	"github.com/Ebon2/cipher/internal/vault"
)

var _ vault.FileManager = (*FileManager)(nil)

type Config interface {
	GetDefaultFileType() string
}

type FileManager struct{
	fileType string
}

func NewFileManager(fileType string) *FileManager {
	return &FileManager{
		fileType: fileType,
	}
}

func NewStandarFileManager(conf Config) *FileManager {
	return &FileManager{
		fileType: conf.GetDefaultFileType(),
	}
}

func (j *FileManager) FilePath(path string, name string) string {
	return filepath.Join(path, "cipher", name + "." + j.fileType)
}

func (j *FileManager) OpenFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func (j *FileManager) SaveFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0600); err != nil {
		return err
	}

	return os.Rename(tmpPath, path)
}