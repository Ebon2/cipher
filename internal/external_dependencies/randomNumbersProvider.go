package external_dependencies

import (
	"crypto/rand"
	"errors"
	"math/big"

	"github.com/Ebon2/cipher/internal/generator"
)

var _ generator.RandomNumbersProvider = RandomNumbersProviderImpl{}

type RandomNumbersProviderImpl struct{}

func NewNumbersProvider() RandomNumbersProviderImpl {
	return RandomNumbersProviderImpl{}
}

func (prov RandomNumbersProviderImpl) GetInt(min int, max int) (int, error) {
	if min > max {
		return 0, errors.New("The min must be lower that max")
	}

	nBig, err := rand.Int(rand.Reader, big.NewInt(int64(max-min+1)))
	if err != nil {
		return 0, err
	}

	return min + int(nBig.Int64()), nil
}
