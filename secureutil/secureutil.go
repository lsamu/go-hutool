package secureutil

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"io"
)

// Md5 MD5加密
func Md5(s string) string {
	h := md5.Sum([]byte(s))
	return hex.EncodeToString(h[:])
}

// Sha1 SHA1加密
func Sha1(s string) string {
	h := sha1.Sum([]byte(s))
	return hex.EncodeToString(h[:])
}

// Sha256 SHA256加密
func Sha256(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// Base64Encode Base64编码
func Base64Encode(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

// Base64EncodeString Base64编码字符串
func Base64EncodeString(s string) string {
	return Base64Encode([]byte(s))
}

// Base64Decode Base64解码
func Base64Decode(s string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(s)
}

// Base64DecodeString Base64解码为字符串
func Base64DecodeString(s string) (string, error) {
	data, err := Base64Decode(s)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
// AESEncrypt AES加密
func AESEncrypt(plaintext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	// 使用GCM模式
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	// 生成随机nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// 加密并附加nonce
	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// AESDecrypt AES解密
func AESDecrypt(ciphertext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("密文太短")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}

// AESEncryptString AES加密字符串
func AESEncryptString(plaintext, key string) (string, error) {
	keyBytes := []byte(key)
	// 确保密钥长度为16, 24, 或 32 字节
	if len(keyBytes) < 32 {
		keyBytes = append(keyBytes, make([]byte, 32-len(keyBytes))...)
	} else if len(keyBytes) > 32 {
		keyBytes = keyBytes[:32]
	}

	encrypted, err := AESEncrypt([]byte(plaintext), keyBytes)
	if err != nil {
		return "", err
	}
	return Base64Encode(encrypted), nil
}

// AESDecryptString AES解密字符串
func AESDecryptString(ciphertext, key string) (string, error) {
	keyBytes := []byte(key)
	// 确保密钥长度为16, 24, 或 32 字节
	if len(keyBytes) < 32 {
		keyBytes = append(keyBytes, make([]byte, 32-len(keyBytes))...)
	} else if len(keyBytes) > 32 {
		keyBytes = keyBytes[:32]
	}

	encrypted, err := Base64Decode(ciphertext)
	if err != nil {
		return "", err
	}

	decrypted, err := AESDecrypt(encrypted, keyBytes)
	if err != nil {
		return "", err
	}
	return string(decrypted), nil
}

// GenerateRSAKeyPair 生成RSA密钥对
func GenerateRSAKeyPair(bits int) (*rsa.PrivateKey, *rsa.PublicKey, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, nil, err
	}
	return privateKey, &privateKey.PublicKey, nil
}

// RSAEncrypt RSA加密
func RSAEncrypt(plaintext []byte, publicKey *rsa.PublicKey) ([]byte, error) {
	return rsa.EncryptPKCS1v15(rand.Reader, publicKey, plaintext)
}

// RSADecrypt RSA解密
func RSADecrypt(ciphertext []byte, privateKey *rsa.PrivateKey) ([]byte, error) {
	return rsa.DecryptPKCS1v15(rand.Reader, privateKey, ciphertext)
}

// RSAEncryptString RSA加密字符串
func RSAEncryptString(plaintext string, publicKey *rsa.PublicKey) (string, error) {
	encrypted, err := RSAEncrypt([]byte(plaintext), publicKey)
	if err != nil {
		return "", err
	}
	return Base64Encode(encrypted), nil
}

// RSADecryptString RSA解密字符串
func RSADecryptString(ciphertext string, privateKey *rsa.PrivateKey) (string, error) {
	encrypted, err := Base64Decode(ciphertext)
	if err != nil {
		return "", err
	}

	decrypted, err := RSADecrypt(encrypted, privateKey)
	if err != nil {
		return "", err
	}
	return string(decrypted), nil
}

// PrivateKeyToPEM 私钥转PEM格式
func PrivateKeyToPEM(privateKey *rsa.PrivateKey) string {
	privateKeyBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privateKeyBytes,
	})
	return string(privateKeyPEM)
}

// PublicKeyToPEM 公钥转PEM格式
func PublicKeyToPEM(publicKey *rsa.PublicKey) (string, error) {
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return "", err
	}
	publicKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	})
	return string(publicKeyPEM), nil
}

// PEMToPrivateKey PEM格式转私钥
func PEMToPrivateKey(pemStr string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, errors.New("无效的PEM格式")
	}
	return x509.ParsePKCS1PrivateKey(block.Bytes)
}

// PEMToPublicKey PEM格式转公钥
func PEMToPublicKey(pemStr string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, errors.New("无效的PEM格式")
	}
	publicKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	return publicKey.(*rsa.PublicKey), nil
}

// GenerateAESKey 生成AES密钥
func GenerateAESKey(length int) ([]byte, error) {
	key := make([]byte, length)
	_, err := rand.Read(key)
	return key, err
}

// GenerateRandomBytes 生成随机字节
func GenerateRandomBytes(length int) ([]byte, error) {
	bytes := make([]byte, length)
	_, err := rand.Read(bytes)
	return bytes, err
}

// GenerateRandomString 生成随机字符串
func GenerateRandomString(length int) (string, error) {
	bytes, err := GenerateRandomBytes(length)
	if err != nil {
		return "", err
	}
	return Base64Encode(bytes)[:length], nil
}