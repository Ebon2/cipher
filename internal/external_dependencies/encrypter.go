package external_dependencies

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"

	"github.com/Ebon2/cipher/internal/vault"
	"golang.org/x/crypto/argon2"
)

const (
	saltSize  = 16
	nonceSize = 12
	keySize   = 32
)

var _ (vault.Crypter) = (*CryptSaver)(nil)

type encryptedEnvelope struct {
	Salt       []byte `json:"salt"`
	Nonce      []byte `json:"nonce"`
	Ciphertext []byte `json:"ciphertext"`
}

type CryptSaver struct{}

// Crypt implements [vault.Crypter].
func (c *CryptSaver) Crypt(data any, password []byte) ([]byte, error) {
	salt := make([]byte, saltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}

	key := deriveKey(password, salt)
	defer clear(key)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	text, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nil, nonce, text, nil)

	env := encryptedEnvelope{
		Salt:       salt,
		Nonce:      nonce,
		Ciphertext: ciphertext,
	}

	return json.Marshal(env)
}

// Decrypt implements [vault.Crypter].
func (c *CryptSaver) Decrypt(rawData []byte, password []byte) ([]byte, error) {
	var env encryptedEnvelope
	if err := json.Unmarshal(rawData, &env); err != nil {
		return nil, errors.New("corrupted encrypted format")
	}

	if len(env.Salt) != saltSize || len(env.Nonce) != nonceSize {
		return nil, errors.New("invalid salt or nonce size")
	}

	key := deriveKey(password, env.Salt)
	defer clear(key)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	plaintext, err := gcm.Open(nil, env.Nonce, env.Ciphertext, nil)
	if err != nil {
		return nil, errors.New("invalid password or corrupted data")
	}

	return plaintext, nil
}

func deriveKey(password, salt []byte) []byte {
	return argon2.IDKey(password, salt, 1, 64*1024, 4, keySize)
}