package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Every stored hash has these settings. To change them, verifyPassword must keep reading the old ones.
const hashPrefix = "$argon2id$v=19$m=65536,t=3,p=4$"

const dummyPasswordHash = hashPrefix +
	"AAAAAAAAAAAAAAAAAAAAAA$" +
	"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

func argon2Key(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 3, 64*1024, 4, 32)
}

func hashPassword(password string) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	return hashPrefix + base64.RawStdEncoding.EncodeToString(salt) + "$" +
		base64.RawStdEncoding.EncodeToString(argon2Key(password, salt))
}

func verifyPassword(password, encoded string) (bool, error) {
	saltAndKey, known := strings.CutPrefix(encoded, hashPrefix)
	encodedSalt, encodedKey, _ := strings.Cut(saltAndKey, "$")
	salt, saltErr := base64.RawStdEncoding.Strict().DecodeString(encodedSalt)
	key, keyErr := base64.RawStdEncoding.Strict().DecodeString(encodedKey)
	if !known || saltErr != nil || keyErr != nil || len(salt) != 16 || len(key) != 32 {
		return false, errors.New("invalid or unsupported password hash")
	}
	return subtle.ConstantTimeCompare(argon2Key(password, salt), key) == 1, nil
}
