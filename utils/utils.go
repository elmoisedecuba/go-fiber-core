package utils

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"math/rand"
	"strconv"
	"strings"

)

// Generate Username
func GetUsername(email string) string {
	// Dividir el string en partes usando el símbolo '@'
	username := strings.Split(email, "@")
	return username[0] // Si no hay '@', retorna el email completo
}

// Generate a custom RandomHash
func RandomHash() string {
	min := 111111111111111111
	max := 999999999999999999
	random := rand.Intn(max-min) + min
	randomString := strconv.Itoa(random)
	hash := sha256.Sum256([]byte(randomString))
	return hex.EncodeToString(hash[:])
}

// Encode String
func EncodeString(text string) string {
	textHash := sha256.Sum256([]byte(text))
	return hex.EncodeToString(textHash[:])
}

// Encode UUID
func EncodeUUID(text string) string {
	textHash := md5.Sum([]byte(text))
	return hex.EncodeToString(textHash[:])
}
