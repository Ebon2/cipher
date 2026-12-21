package vault

type Auth func() (string, []byte, error)

type VaultRepository interface {
	GetVault(username string, password []byte) (*Vault, error)
	SaveVault(vault *Vault, password []byte) error
}

type VaultService struct {
	auth       Auth
	repository VaultRepository
}

func (vs *VaultService) ChangeMasterPassword() error {
	//TODO
	panic("unimplemented")
}

func NewVaultService(authMethod Auth, repository VaultRepository) VaultService {
	return VaultService{
		auth:       authMethod,
		repository: repository,
	}
}

func (vs *VaultService) GetPasswordById(index int) (*PasswordEntry, error) {
	vault, err := vs.getVault()
	if err != nil {
		return nil, err
	}

	return vault.getPasswordById(index)
}

func (vs *VaultService) GetAllPasswords() ([]PasswordEntry, error) {
	vault, err := vs.getVault()
	if err != nil {
		return nil, err
	}

	return vault.Passwords, nil
}

func (vs *VaultService) ModifyEntry(
	id int,
	domainName string,
	username string,
	password string,
) error {
	// TODO
	panic("Method not implemented")
}

func (vs *VaultService) RemovePassword(id int) error {
	username, pw, err := vs.auth()
	if err != nil {
		return err
	}
	defer clear(pw)

	vault, err := vs.repository.GetVault(username, pw)
	if err != nil {
		return err
	}

	if err := vault.removePassword(id); err != nil {
		return err
	}

	return vs.repository.SaveVault(vault, pw)
}

func (vs *VaultService) GetPasswords(domainName string, username string) ([]PasswordEntry, error) {
	vault, err := vs.getVault()
	if err != nil {
		return nil, err
	}

	return vault.getPasswords(domainName, username)
}

func (vs *VaultService) SaveEntry(domainName string, username string, password string) error {
	owner, pw, err := vs.auth()
	if err != nil {
		return err
	}
	defer clear(pw)

	vault, err := vs.repository.GetVault(owner, pw)
	if err != nil {
		return err
	}

	vault.saveEntry(domainName, username, password)

	return vs.repository.SaveVault(vault, pw)
}

func (vs *VaultService) getVault() (*Vault, error) {
	username, pw, err := vs.auth()
	if err != nil {
		return nil, err
	}
	defer clear(pw)

	vault, err := vs.repository.GetVault(username, pw)

	return vault, err
}
