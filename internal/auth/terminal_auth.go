package auth

import (
	"fmt"
	"os"

	"github.com/Ebon2/cipher/internal/vault"
	"golang.org/x/term"
)

var _ vault.Auth = (*TerminalAuth)(nil).Auth
type Config interface {
	GetDefaultUsername() string
}

type TerminalAuth struct {
	conf Config
	username string
}

func NewTerminalAuth(conf Config) *TerminalAuth {
	var username string
	if conf != nil {
		username = conf.GetDefaultUsername()
	}
	return &TerminalAuth{
		username: username,
		conf:     conf,
	}
}

func (t *TerminalAuth) SetUsername(username string) {
	t.username = username
}

func (t *TerminalAuth) Auth() (string, []byte, error) {
	if t.username == "" {
		fmt.Print("Profile: ")
	
		if _, err := fmt.Scanln(&t.username); err != nil {
			return "", nil, err
		}
	}

	fmt.Print("Master Password: ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", nil, err
	}

	return t.username, password, nil
}