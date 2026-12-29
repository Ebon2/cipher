package vault

import (
	"errors"
	"fmt"
	"slices"
)

type Vault struct {
	Owner     string
	Passwords []PasswordEntry
}

func (v *Vault) getPasswordById(index int) (*PasswordEntry, error) {
	if len(v.Passwords) <= index {
		return nil, fmt.Errorf("index out of range")
	}
	return &v.Passwords[index], nil
}

func UpdateEntry() {
	//TODO
	panic("Not implemented yet")
}

func (v *Vault) saveEntry(domainName string, username string, password string) {
	newPassword := PasswordEntry{
		Id:       len(v.Passwords),
		Username: username,
		Site:     domainName,
		Password: password,
	}

	v.Passwords = append(v.Passwords, newPassword)
}

func (v *Vault) removePassword(id int) error {
	if id < 0 || id >= len(v.Passwords) {
		return errors.New("password id out of range")
	}

	v.Passwords = slices.Delete(v.Passwords, id, id+1)

	for i := id; i < len(v.Passwords); i++ {
		v.Passwords[i].Id = i
	}

	return nil
}

func (v *Vault) getPasswords(domainName string, username string) ([]PasswordEntry, error) {
	var found []PasswordEntry

	for _, entry := range v.Passwords {
		matchDomain := domainName == "" || entry.Site == domainName
		matchUser := username == "" || entry.Username == username

		if matchDomain && matchUser {
			found = append(found, entry)
		}
	}

	if len(found) == 0 {
		return nil, errors.New("no matching entries found")
	}

	return found, nil
}

type PasswordEntry struct {
	Id       int
	Username string
	Site     string
	Password string
}
