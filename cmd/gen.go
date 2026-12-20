package cmd

import (
	"fmt"
	"os"

	"github.com/Ebon2/cipher/internal/external_dependencies"
	"github.com/Ebon2/cipher/internal/generator"
	"github.com/spf13/cobra"
)

var genArgs = generator.DefaultArguments()

var genCMD = &cobra.Command{
	Use:                    "gen",
	Aliases:                []string{"generate", "g", "generator"},
	SuggestFor:             []string{},
	Short:                  "Generate new password",
	Long:                   "",
	Example:                "cipher gen -l 10",

	RunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().NFlag() == 0 || !genArgs.HasAnyArg() { 
			return cmd.Help()
		}



		numberGenerator := external_dependencies.NewNumbersProvider()
		gen := generator.NewGenerator(numberGenerator)

		pw, err := gen.GenerateNewPassword(genArgs)
		
		if err != nil {
			return err
		}
		defer clear(pw)

		fmt.Println(string(pw))
		
		return nil
	},
	
	CompletionOptions:          cobra.CompletionOptions{
		DisableDefaultCmd:   true,  // Oculta/desactiva el subcomando "cipher completion"
		HiddenDefaultCmd:    true,  // Lo deja funcionando, pero lo esconde de --help
		DisableNoDescFlag:   true,  // Quita el flag --no-descriptions
		DisableDescriptions: true,  // No muestra descripciones al presionar Tab
	},
	TraverseChildren:           false,
	SilenceUsage:               true,
	SuggestionsMinimumDistance: 0,
}

func init() {
	genCMD.Flags().IntVarP(&genArgs.Length, "length", "l", genArgs.Length, "password length")
	genCMD.Flags().BoolVarP(&genArgs.UpperCase, "upper", "C", genArgs.UpperCase, "include uppercase letters")
	genCMD.Flags().BoolVarP(&genArgs.LowerCase, "lower", "c", genArgs.LowerCase, "include lowercase letters")
	genCMD.Flags().BoolVarP(&genArgs.Numbers, "numbers", "n", genArgs.Numbers, "include numbers")
	genCMD.Flags().BoolVarP(&genArgs.SpecialChars, "special", "s", genArgs.SpecialChars, "include special chars (default \"!@#$%^&*()-_=+[]{}|;:,.<>?\")")
	genCMD.Flags().StringVar(&genArgs.CustomSpecialChars, "custom-special", genArgs.CustomSpecialChars, "include custom special chars")
}

// temporal test
func Execute() {
	if err := genCMD.Execute(); err != nil {
		os.Exit(1)
	}
}