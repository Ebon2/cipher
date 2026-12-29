package cmd

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Ebon2/cipher/internal/auth"
	"github.com/Ebon2/cipher/internal/crypt"
	"github.com/Ebon2/cipher/internal/file_manager"
	"github.com/Ebon2/cipher/internal/vault"
	"github.com/atotto/clipboard"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var separator = "\n" + strings.Repeat("=", 20) + "\n"

type vaultArgsStruct struct {
	username           string
	domain             string
	print bool
	changePassword     bool
	owner              string
}

var vaultArgs = &vaultArgsStruct{}

var vaultCMD = &cobra.Command{
	Use:        "vault",
	Aliases:    []string{"v"},
	SuggestFor: []string{},
	Short:      "save password",
	Long:       "",
	Example:    "cipher vault save username domain\ncipher vault find\ncipher vault rm 0",

	RunE: func(cmd *cobra.Command, args []string) error {
		if vaultArgs.changePassword {
			sv, err := initService(vaultArgs.owner)
			if err != nil {
				return err
			}

			return sv.ChangeMasterPassword()
		} else {
			cmd.Help()
		}

		return nil
	},

	CompletionOptions: cobra.CompletionOptions{
		DisableDefaultCmd:   true,
		HiddenDefaultCmd:    true,
		DisableNoDescFlag:   true,
		DisableDescriptions: true,
	},
	TraverseChildren:           false,
	SilenceUsage:               true,
	SuggestionsMinimumDistance: 0,
}

var (
	newVaultCMD = &cobra.Command{
		Use:          "save [username] [domain]",
		Args:         cobra.MaximumNArgs(2),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) >= 1 && vaultArgs.username == "" {
				vaultArgs.username = args[0]
			}
			if len(args) >= 2 && vaultArgs.domain == "" {
				vaultArgs.domain = args[1]
			}
			return newEntry(vaultArgs.owner, vaultArgs.domain, vaultArgs.username, nil)
		},
	}
	findVaultCMD = &cobra.Command{
		Use:          "find [username] [domain]",
		Args:         cobra.MaximumNArgs(2),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) >= 1 && vaultArgs.username == "" {
				vaultArgs.username = args[0]
			}
			if len(args) >= 2 && vaultArgs.domain == "" {
				vaultArgs.domain = args[1]
			}
			return findPasswords(vaultArgs.owner, vaultArgs.domain, vaultArgs.username)
		},
	}
	seePasswordCMD = &cobra.Command{
		Use:          "see <id>",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			index, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid id %q: must be a number", args[0])
			}
			if index < 0 {
				return fmt.Errorf("id must be >= 0")
			}
			return seePassword(vaultArgs.owner, vaultArgs.print, index)
		},
	}
	deleteVaultCMD = &cobra.Command{
		Use:          "rm <index>",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			index, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("invalid id %q: must be a number", args[0])
			}
			if index < 0 {
				return fmt.Errorf("id must be >= 0")
			}
			return removeEntry(vaultArgs.owner, index)
		},
	}
)

func initService(owner string) (*vault.VaultService, error) {
	termAuth := auth.NewTerminalAuth()
	if owner != "" {
		termAuth.SetUsername(owner)
	}

	fileManager := file_manager.NewStandarFileManager()
	crypter := &crypt.CryptSaver{}

	repo, err := vault.NewVaultRepositoryWithStandarPath(crypter, fileManager)
	if err != nil {
		return nil, err
	}

	vs := vault.NewVaultService(
		termAuth.Auth,
		repo,
	)

	return &vs, nil
}

func newEntry(owner, domain, username string, password []byte) error {
	defer clear(password)
	sv, err := initService(owner)
	if err != nil {
		return err
	}

	if username == "" {
		fmt.Print("Username: ")

		if _, err := fmt.Scanln(&username); err != nil {
			return err
		}
	}

	if len(password) == 0 {
		fmt.Print("Password: ")
		password, err = term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			return err
		}	
		defer clear(password)
	}

	return sv.SaveEntry(domain, username, string(password))
}

func seePassword(owner string, print bool, index int) error {
	sv, err := initService(owner)
	if err != nil {
		return err
	}

	entry, err := sv.GetPasswordById(index)
	if err != nil {
		return err
	}

	if err := clipboard.WriteAll(entry.Password); err != nil {
		return fmt.Errorf("failed to copy to clipboard: %w", err)
	}

	fmt.Println("Password copied to clipboard.")

	if print {
		fmt.Println(entry.Password)
	}

	return nil
}

func findPasswords(owner, domain, username string,) error {
	sv, err := initService(owner)
	if err != nil {
		return err
	}

	var passwords []vault.PasswordEntry
	if username == "" && domain == "" {
		passwords, err = sv.GetAllPasswords()
		if err != nil {
			return err
		}
	} else {
		passwords, err = sv.GetPasswords(domain, username)
		if err != nil {
			return err
		}
	}

	printPasswords(passwords)
	return nil
}

func removeEntry(owner string, index int) error {
	sv, err := initService(owner)
	if err != nil {
		return err
	}

	return sv.RemovePassword(index)
}

func printPasswords(values []vault.PasswordEntry) {
	for _, v := range values {
		fmt.Printf(
			separator+
				"id: %d\nusername: %s\nsite: %s"+
				separator,
			v.Id, v.Username, v.Site)
	}
}

func InitVaultCMD() *cobra.Command {
	vaultCMD.Flags().BoolVar(&vaultArgs.changePassword, "change-master-password", false, "change the profile master password")

	vaultCMD.PersistentFlags().StringVarP(&vaultArgs.username, "username", "u", "", "entry username")
	vaultCMD.PersistentFlags().StringVarP(&vaultArgs.domain, "domain", "d", "", "entry domain")

	seePasswordCMD.Flags().BoolVarP(&vaultArgs.print, "print", "p", false, "print in stdout")

	vaultCMD.AddCommand(newVaultCMD)
	vaultCMD.AddCommand(findVaultCMD)
	vaultCMD.AddCommand(deleteVaultCMD)
	vaultCMD.AddCommand(seePasswordCMD)

	vaultCMD.PersistentFlags().StringVarP(&vaultArgs.owner, "User", "U", "", "Owner of the vault")
	return vaultCMD
}
