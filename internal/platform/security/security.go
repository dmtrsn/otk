package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type Bcrypt struct {
	cost int
}

func NewBcrypt(cost int) Bcrypt {
	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		cost = bcrypt.DefaultCost
	}
	return Bcrypt{cost: cost}
}

func (b Bcrypt) Hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), b.cost)
	return string(hash), err
}

func (b Bcrypt) Compare(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

type Cipher struct {
	aead           cipher.AEAD
	fingerprintKey []byte
}

func NewCipher(encodedKey string, development bool) (*Cipher, error) {
	key, err := decodeKey(encodedKey)
	if err != nil && development && encodedKey == "" {
		sum := sha256.Sum256([]byte("otk-development-only-card-key"))
		key = sum[:]
		err = nil
	}
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("создание шифра: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("создание AES-GCM: %w", err)
	}
	fingerprintKey := hmac.New(sha256.New, key)
	_, _ = fingerprintKey.Write([]byte("otk-card-fingerprint-v1"))

	return &Cipher{aead: aead, fingerprintKey: fingerprintKey.Sum(nil)}, nil
}

func (c *Cipher) Encrypt(plain string) ([]byte, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("генерация nonce: %w", err)
	}
	return c.aead.Seal(nonce, nonce, []byte(plain), []byte("transport-card")), nil
}

func (c *Cipher) Decrypt(ciphertext []byte) (string, error) {
	if len(ciphertext) < c.aead.NonceSize() {
		return "", errors.New("повреждённые зашифрованные данные")
	}
	nonce, payload := ciphertext[:c.aead.NonceSize()], ciphertext[c.aead.NonceSize():]
	plain, err := c.aead.Open(nil, nonce, payload, []byte("transport-card"))
	if err != nil {
		return "", fmt.Errorf("расшифровка номера карты: %w", err)
	}
	return string(plain), nil
}

func (c *Cipher) Fingerprint(number string) []byte {
	mac := hmac.New(sha256.New, c.fingerprintKey)
	_, _ = mac.Write([]byte(number))
	return mac.Sum(nil)
}

func decodeKey(value string) ([]byte, error) {
	if value == "" {
		return nil, errors.New("ключ шифрования карт не задан")
	}
	if decoded, err := base64.StdEncoding.DecodeString(value); err == nil && len(decoded) == 32 {
		return decoded, nil
	}
	if len(value) == 32 {
		return []byte(value), nil
	}
	return nil, errors.New("CARD_ENCRYPTION_KEY должен содержать 32 байта или их base64-представление")
}

func NewToken(bytes int) (string, error) {
	value := make([]byte, bytes)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

type Tokens struct{}

func (Tokens) New() (string, []byte, error) {
	token, err := NewToken(32)
	if err != nil {
		return "", nil, err
	}
	return token, HashToken(token), nil
}

func (Tokens) Hash(token string) []byte {
	return HashToken(token)
}
