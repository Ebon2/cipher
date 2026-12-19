package main

import (
	"fmt"
	"os"

	"github.com/Ebon2/cipher/internal/external_dependencies"
	"github.com/Ebon2/cipher/internal/generator"
)

func main() {
	numberGenerator := external_dependencies.NewNumbersProvider()
	gen := generator.NewGenerator(numberGenerator)

	args := generator.DefaultArguments()
	args.CustomSpecialChars += "!@#$%-_"

	pw, err := gen.GenerateNewPassword(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	defer clear(pw)

	fmt.Println(string(pw))
}