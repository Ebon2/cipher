package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCMD = &cobra.Command{
	Use:       "cipher",
	Short:     "A password generator",
	Example:   "cipher gen -l 10 -Ccn",
}

func Execute() {
	rootCMD.AddCommand(InitGenCMD())
	rootCMD.AddCommand(InitVaultCMD())
	if err := rootCMD.Execute(); err != nil {
		os.Exit(1)
	}
}