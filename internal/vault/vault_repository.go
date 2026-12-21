package vault

import (
	"encoding/json"
	"errors"
	"os"
)

type Crypter interface {
	Crypt(data, password []byte) ([]byte, error)
	Decrypt(rawData, password []byte) ([]byte, error)
}

type FileManager interface {
	SaveFile(path string, data []byte) error
	OpenFile(path string) ([]byte, error)
	FilePath(path, name string) string
}
var _ VaultRepository = (*VaultRepositoryImpl)(nil)

type VaultRepositoryImpl struct {
	basePath string
	crypter Crypter
	fileManager FileManager
}

func NewVaultRepository(
	basePath string,
	crypter Crypter,
	fileManager FileManager,
) VaultRepositoryImpl {
	return VaultRepositoryImpl{
		basePath:    basePath,
		crypter:     crypter,
		fileManager: fileManager,
	}
}

func NewVaultRepositoryWithStandarPath(
	crypter Crypter,
	fileManager FileManager,
) (*VaultRepositoryImpl, error) {
	basePath, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	return &VaultRepositoryImpl{
		basePath:    basePath,
		crypter:     crypter,
		fileManager: fileManager,
	}, nil
}

// GetVault implements [vault.VaultRepository].
func (v *VaultRepositoryImpl) GetVault(username string, password []byte) (*Vault, error) {
	file := v.fileManager.FilePath(v.basePath, username)

	rawData, err := v.fileManager.OpenFile(file)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &Vault{
				Owner:     username,
				Passwords: []PasswordEntry{},
			}, nil
		}
		return nil, err
	}

	decryptedData, err := v.crypter.Decrypt(rawData, password)
	if err != nil {
		return nil, err
	}

	var vault Vault
	if err := json.Unmarshal(decryptedData, &vault); err != nil {
		return nil, err
	}

	return &vault, nil
}

// SaveVault implements [vault.VaultRepository].
func (v *VaultRepositoryImpl) SaveVault(vault *Vault, password []byte) error {
	rawData, err := json.Marshal(vault)
	if err != nil {
		return err
	}

	cryptedData, err := v.crypter.Crypt(rawData, password)
	if err != nil {
		return err
	}

	file := v.fileManager.FilePath(v.basePath, vault.Owner)

	return v.fileManager.SaveFile(file, cryptedData)
}