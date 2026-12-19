package generator

import "errors"

const(
	lowerChars   = "abcdefghijklmnopqrstuvwxyz"
	upperChars   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	numbers      = "0123456789"
	specialChars = "!@#$%^&*()-_=+[]{}|;:,.<>?"
)

type RandomNumbersProvider interface {
	GetInt(min int, max int) (int, error)
}

type GeneratorArguments struct {
	Length int
	Numbers bool
	SpecialChars bool
	LowerCase bool
	UpperCase bool
}

func DefaultArguments() GeneratorArguments {
	return GeneratorArguments{
		Length:       16,
		Numbers:      true,
		SpecialChars: true,
		LowerCase:    true,
		UpperCase:    true,
	}
}

type Generator struct {
	nProvider RandomNumbersProvider  
}

func NewGenerator(nProvider RandomNumbersProvider) *Generator {
	return &Generator{ nProvider: nProvider }
}

func (g *Generator) GenerateNewPassword(args GeneratorArguments) ([]rune, error) {
	if !(args.Length > 0)  {
		return nil, errors.New("Length must be greatter that 0")
	}

	anyArg := args.LowerCase || args.UpperCase || args.Numbers || args.SpecialChars 
	if anyArg {
		return nil, errors.New("Must select some type of character")
	}

	allChars := ""
	var pool []string

	if args.LowerCase {
		allChars += lowerChars
		pool = append(pool, lowerChars)
	}
	if args.UpperCase {
		allChars += upperChars
		pool = append(pool, upperChars)
	}
	if args.Numbers {
		allChars += numbers
		pool = append(pool, numbers)
	}
	if args.SpecialChars {
		allChars += specialChars
		pool = append(pool, specialChars)
	}

	if len(pool) > args.Length {
		return nil, errors.New("The type of characters is greater that the password length")
	}

	passw := make([]rune, 0, args.Length)

	for _, strings := range pool {
		index, err := g.nProvider.GetInt(0, len(strings) -1)
		if err != nil {
			return nil, err
		}

		passw = append(
			passw, 
			rune(strings[index]),
		)
	}

	for len(passw) < args.Length {
		index, err := g.nProvider.GetInt(0, len(allChars) -1)
		if err != nil {
			return nil, err
		}

		passw = append(
			passw,
			rune(allChars[index]),
		)
	}

	for i := len(passw) - 1; i > 0; i-- {
		j, err := g.nProvider.GetInt(0, i)
		if err != nil {
			return nil, err
		}
		
		passw[i], passw[j] = passw[j], passw[i]
	}

	return passw, nil
}