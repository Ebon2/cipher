package external_dependencies

import (
	"fmt"
	"os"

	"github.com/Ebon2/cipher/internal/vault"
	"golang.org/x/term"
)

var _ vault.Auth = (*TerminalAuth)(nil).Auth

type TerminalAuth struct {
	username string
}

func (t *TerminalAuth) Auth() (string, []byte, error) {
	fmt.Print("Username: ")

	var username string
	if _, err := fmt.Scanln(&username); err != nil {
		return "", nil, err
	}

	fmt.Print("Password: ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", nil, err
	}

	return username, password, nil
}