package generator

import "errors"

//const (
//	lowerChars   = "abcdefghijklmnñopqrstuvwxyz"
//	upperChars   = "ABCDEFGHIJKLMNÑOPQRSTUVWXYZ"
//	numbers      = "0123456789"
//	specialChars = "!@#$%^&*()-_=+[]{}|;:,.<>?"
//)

type GetRandom func(min int, max int) (int, error)

type Config interface {
	GetLowerChars() string
	GetUpperChars() string
	GetNumbers() string
	GetSpecialChars() string
}
type GeneratorArguments struct {
	Length             int
	Numbers            bool
	SpecialChars       bool
	LowerCase          bool
	UpperCase          bool
	CustomSpecialChars string
}

func DefaultArguments() GeneratorArguments {
	return GeneratorArguments{
		Length:             16,
		Numbers:            true,
		SpecialChars:       true,
		LowerCase:          true,
		UpperCase:          true,
		CustomSpecialChars: "",
	}
}

func EmptyArguments() GeneratorArguments {
	return GeneratorArguments{
		Length:             0,
		Numbers:            false,
		SpecialChars:       false,
		LowerCase:          false,
		UpperCase:          false,
		CustomSpecialChars: "",
	}
}

func (args GeneratorArguments) HasAnyArg() bool {
	return args.LowerCase || args.UpperCase || args.Numbers || args.SpecialChars || args.CustomSpecialChars != ""
}

type Generator struct {
	randomGen    GetRandom
	lowerChars   string
	upperChars   string
	numbers      string
	specialChars string
}

func NewGenerator(nProvider GetRandom, conf Config) *Generator {
	return &Generator{
		randomGen: nProvider,
		lowerChars: conf.GetLowerChars(),
		upperChars: conf.GetUpperChars(),
		numbers: conf.GetNumbers(),
		specialChars: conf.GetSpecialChars(),
	}
}

func (g *Generator) GenerateNewPassword(args GeneratorArguments) ([]rune, error) {
	if !(args.Length > 0) {
		return nil, errors.New("Length must be greatter that 0")
	}

	if !args.HasAnyArg() {
		return nil, errors.New("Must select some type of character")
	}

	var allChars []rune
	var pool [][]rune

	if args.LowerCase {
		r := []rune(g.lowerChars)
		allChars = append(allChars, r...)
		pool = append(pool, r)
	}
	if args.UpperCase {
		r := []rune(g.upperChars)
		allChars = append(allChars, r...)
		pool = append(pool, r)
	}
	if args.Numbers {
		r := []rune(g.numbers)
		allChars = append(allChars, r...)
		pool = append(pool, r)
	}
	if args.SpecialChars || args.CustomSpecialChars != "" {
		var r []rune

		if args.CustomSpecialChars != "" {
			r = []rune(args.CustomSpecialChars)
		} else {
			r = []rune(g.specialChars)
		}

		allChars = append(allChars, r...)
		pool = append(pool, r)
	}

	if len(pool) > args.Length {
		return nil, errors.New("The type of characters is greater that the password length")
	}

	passw := make([]rune, 0, args.Length)

	for _, charset := range pool {
		index, err := g.randomGen(0, len(charset)-1)
		if err != nil {
			return nil, err
		}
		passw = append(passw, charset[index])
	}

	for len(passw) < args.Length {
		index, err := g.randomGen(0, len(allChars)-1)
		if err != nil {
			return nil, err
		}
		passw = append(passw, allChars[index])
	}

	for i := len(passw) - 1; i > 0; i-- {
		j, err := g.randomGen(0, i)
		if err != nil {
			return nil, err
		}

		passw[i], passw[j] = passw[j], passw[i]
	}

	return passw, nil
}
