package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// HashPassword 使用bcrypt哈希密码
func HashPassword(password string, cost int) (string, error) {
	if cost == 0 {
		cost = bcrypt.DefaultCost
	}
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}
	return string(hashedBytes), nil
}

// VerifyPassword 验证密码
func VerifyPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

// AESEncrypt AES加密
func AESEncrypt(plaintext, key, iv string) (string, error) {
	// 确保key和iv长度正确
	keyBytes := padKey(key, 32) // AES-256需要32字节
	ivBytes := padKey(iv, 16)   // IV需要16字节

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	// 使用PKCS7填充
	plaintextBytes := []byte(plaintext)
	padding := aes.BlockSize - len(plaintextBytes)%aes.BlockSize
	padText := make([]byte, padding)
	for i := range padText {
		padText[i] = byte(padding)
	}
	plaintextBytes = append(plaintextBytes, padText...)

	ciphertext := make([]byte, aes.BlockSize+len(plaintextBytes))
	copy(ciphertext[:aes.BlockSize], ivBytes)

	mode := cipher.NewCBCEncrypter(block, ivBytes)
	mode.CryptBlocks(ciphertext[aes.BlockSize:], plaintextBytes)

	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// AESDecrypt AES解密
func AESDecrypt(ciphertext, key, iv string) (string, error) {
	keyBytes := padKey(key, 32)
	ivBytes := padKey(iv, 16)

	ciphertextBytes, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64: %w", err)
	}

	if len(ciphertextBytes) < aes.BlockSize {
		return "", fmt.Errorf("ciphertext too short")
	}

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	mode := cipher.NewCBCDecrypter(block, ivBytes)
	mode.CryptBlocks(ciphertextBytes, ciphertextBytes)

	// 去除PKCS7填充
	padding := int(ciphertextBytes[len(ciphertextBytes)-1])
	if padding < 1 || padding > aes.BlockSize {
		return "", fmt.Errorf("invalid padding")
	}

	return string(ciphertextBytes[:len(ciphertextBytes)-padding]), nil
}

// padKey 填充密钥到指定长度
func padKey(key string, length int) []byte {
	keyBytes := []byte(key)
	if len(keyBytes) >= length {
		return keyBytes[:length]
	}

	// 使用SHA256哈希扩展
	hash := sha256.Sum256(keyBytes)
	return hash[:length]
}

// GenerateRandomString 生成随机字符串
func GenerateRandomString(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate random string: %w", err)
	}
	return hex.EncodeToString(bytes)[:length], nil
}

// GenerateToken 生成JWT token
func GenerateToken(username, secret string, expireHours int) (string, error) {
	// 这里简化处理，实际应该使用JWT库
	//token := fmt.Sprintf("%s:%s:%d",
	//	base64.StdEncoding.EncodeToString([]byte(username)),
	//	hex.EncodeToString([]byte(time.Now().String())),
	//	time.Now().Add(time.Duration(expireHours)*time.Hour).Unix(),
	//)
	//
	//// 使用HMAC签名
	//signature := sha256.Sum256([]byte(token + secret))
	//token = token + ":" + hex.EncodeToString(signature[:])
	//
	//return token, nil
	// 创建声明（Claims）
	claims := jwt.MapClaims{
		"username": username,
		"exp":      time.Now().Add(time.Duration(expireHours) * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}

	// 创建令牌对象，使用HS256算法
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 使用密钥签名并返回完整令牌
	return token.SignedString([]byte(secret))
}

// VerifyToken 验证token
func VerifyToken(token, secret string) (string, bool, error) {
	parts := strings.Split(token, ":")
	if len(parts) != 4 {
		return "", false, fmt.Errorf("invalid token format")
	}

	// 验证签名
	content := strings.Join(parts[:3], ":")
	expectedSig := sha256.Sum256([]byte(content + secret))
	actualSig, err := hex.DecodeString(parts[3])
	if err != nil {
		return "", false, fmt.Errorf("invalid signature format")
	}

	if !compareSignatures(expectedSig[:], actualSig) {
		return "", false, fmt.Errorf("invalid signature")
	}

	// 验证过期时间
	expireTime := parts[2]
	var exp int64
	fmt.Sscanf(expireTime, "%d", &exp)
	if time.Now().Unix() > exp {
		return "", false, fmt.Errorf("token expired")
	}

	// 解码用户名
	usernameBytes, err := base64.StdEncoding.DecodeString(parts[0])
	if err != nil {
		return "", false, fmt.Errorf("invalid username encoding")
	}

	return string(usernameBytes), true, nil
}

// compareSignatures 安全比较签名
func compareSignatures(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}

	var result byte
	for i := 0; i < len(a); i++ {
		result |= a[i] ^ b[i]
	}
	return result == 0
}

// MaskSensitiveData 屏蔽敏感数据
func MaskSensitiveData(data string) string {
	if len(data) <= 4 {
		return "****"
	}
	return data[:2] + "****" + data[len(data)-2:]
}
