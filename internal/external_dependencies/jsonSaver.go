package external_dependencies

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/Ebon2/cipher/internal/vault"
)

var _ vault.VaultRepository = (*JsonSaver)(nil)

type JsonSaver struct {
	basePath string
}

func NewJsonSaver(basePath string) *JsonSaver {
	return &JsonSaver{basePath: basePath}
}

func StandarJsonSaver() (*JsonSaver, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	return &JsonSaver{basePath: filepath.Join(configDir, "cipher")}, nil
}

func (j *JsonSaver) GetVault(username string, password []byte) (*vault.Vault, error) {
	v, err := loadJSONFile[vault.Vault](j.vaultPath(username))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &vault.Vault{
				Owner:     username,
				Passwords: []vault.PasswordEntry{},
			}, nil
		}
		return nil, err
	}

	return &v, nil
}

func (j *JsonSaver) SaveVault(v *vault.Vault) error {
	return saveJsonFile(j.vaultPath(v.Owner), v)
}

func saveJsonFile(path string, v any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	// 2. Serializa el struct a bytes JSON (MarshalIndent lo deja legible; en producción/cifrado usa Marshal)
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}

	// 3. Escribe en un archivo temporal con permisos restrictivos (0600)
	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0600); err != nil {
		return err
	}

	// 4. Reemplaza el archivo original de forma atómica
	return os.Rename(tmpPath, path)
}

func loadJSONFile[T any](path string) (T, error) {
	var zero T // valor cero del tipo T (ej. Vault{} vacío)

	data, err := os.ReadFile(path)
	if err != nil {
		return zero, err
	}

	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return zero, err
	}

	return value, nil
}

func (j *JsonSaver) vaultPath(username string) string {
	return filepath.Join(j.basePath, username+".json")
}