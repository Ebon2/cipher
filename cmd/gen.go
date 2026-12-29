package cmd

import (
	"fmt"
	"os"

	"github.com/Ebon2/cipher/internal/generator"
	"github.com/atotto/clipboard"
	"github.com/spf13/cobra"
)

type genArgsStruct struct {
	gen generator.GeneratorArguments
	save bool
	copy bool
	print bool
	username string
	domain string
	owner string
}

var genArgs = &genArgsStruct{
	gen: generator.DefaultArguments(),
}

var genCMD = &cobra.Command{
	Use:        "gen",
	Aliases:    []string{"generate", "g", "generator"},
	SuggestFor: []string{},
	Short:      "Generate new password",
	Long:       "",
	Example:    "cipher gen -l 10",

	RunE: func(cmd *cobra.Command, args []string) error {
		var pw []rune
		if cmd.Flags().NFlag() == 0 || !genArgs.gen.HasAnyArg() {
			return cmd.Help()
		}

		numberGenerator := generator.GetInt
		gen := generator.NewGenerator(numberGenerator)

		for{
			var err error
			pw, err = gen.GenerateNewPassword(genArgs.gen)
			if err != nil {
				return err
			}

			if genArgs.print {
				fmt.Println(string(pw))
			}
			var input string
			fmt.Fprint(os.Stderr, "Regenerate? (y/N): ")
			fmt.Scanln(&input)
			if input != "y" && input != "Y" {
				break
			}
			clear(pw)
		}
		defer clear(pw)

		if genArgs.copy {
			if err := clipboard.WriteAll(string(pw)); err != nil {
				return fmt.Errorf("failed to copy to clipboard: %w", err)
			}
		}

		if genArgs.save {
			return newEntry(genArgs.owner, genArgs.domain, genArgs.username, []byte(string(pw)))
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

func InitGenCMD() *cobra.Command {
	genCMD.Flags().IntVarP(&genArgs.gen.Length, "length", "l", genArgs.gen.Length, "password length")
	genCMD.Flags().BoolVarP(&genArgs.gen.UpperCase, "upper", "C", genArgs.gen.UpperCase, "include uppercase letters")
	genCMD.Flags().BoolVarP(&genArgs.gen.LowerCase, "lower", "c", genArgs.gen.LowerCase, "include lowercase letters")
	genCMD.Flags().BoolVarP(&genArgs.gen.Numbers, "numbers", "n", genArgs.gen.Numbers, "include numbers")
	genCMD.Flags().BoolVarP(&genArgs.gen.SpecialChars, "special", "s", genArgs.gen.SpecialChars, "include special chars (default \"!@#$%^&*()-_=+[]{}|;:,.<>?\")")
	genCMD.Flags().StringVar(&genArgs.gen.CustomSpecialChars, "custom-special", genArgs.gen.CustomSpecialChars, "include custom special chars")
	genCMD.Flags().BoolVar(&genArgs.copy, "copy-clipboard", false, "copy to clipboard")
	genCMD.Flags().BoolVarP(&genArgs.print, "print", "p", true, "print the generatedPassword")
	genCMD.Flags().BoolVar(&genArgs.save, "save", false, "save the password")
	

	genCMD.Flags().StringVarP(&genArgs.username, "username", "u", "", "entry username")
	genCMD.Flags().StringVarP(&genArgs.domain, "domain", "d", "", "entry domain")
	genCMD.Flags().StringVarP(&genArgs.owner, "User", "U", "", "Owner of the vault")

	return genCMD
}
