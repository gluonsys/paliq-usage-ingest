package utils

import (
	"crypto/rand"
	"crypto/sha512"
	"encoding/json"
	"math/big"
)

func GenerateRandomString(n int) (string, error) {
	const letters = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz-"
	ret := make([]byte, n)
	for i := 0; i < n; i++ {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
		if err != nil {
			return "", err
		}
		ret[i] = letters[num.Int64()]
	}

	return string(ret), nil
}

func HashPassword(password string, salt []byte) (string, error) {
	h := sha512.New()
	_, err := h.Write([]byte(password))
	if err != nil {
		return "", err
	}
	bs := h.Sum(salt)
	return string(bs), err
}

func GetHashSalt(apiKeySecret, region string) ([]byte, error) {
	secretStored, err := GetSecret(apiKeySecret, region)
	if err != nil {
		return nil, err
	}
	type Secret struct {
		HashSalt string `json:"hash_salt"`
	}
	var secret Secret
	err = json.Unmarshal([]byte(secretStored), &secret)
	if err != nil {
		return nil, err
	}
	return []byte(secret.HashSalt), nil
}
