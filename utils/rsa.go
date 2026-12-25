package utils

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"errors"
)

// RSASign 使用商户 RSA 私钥（PKCS8，Base64）对数据进行 SHA256withRSA 签名，返回 Base64 编码的签名。
func RSASign(data, privateKeyB64 string) (string, error) {
	keyBytes, err := base64.StdEncoding.DecodeString(privateKeyB64)
	if err != nil {
		return "", err
	}

	key, err := x509.ParsePKCS8PrivateKey(keyBytes)
	if err != nil {
		return "", err
	}

	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return "", errors.New("not an RSA private key")
	}

	hash := sha256.Sum256([]byte(data))
	sig, err := rsa.SignPKCS1v15(rand.Reader, rsaKey, crypto.SHA256, hash[:])
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(sig), nil
}

// RSAVerify 使用平台 RSA 公钥（X509，Base64）验证 SHA256withRSA 签名。
func RSAVerify(data, signatureB64, publicKeyB64 string) (bool, error) {
	keyBytes, err := base64.StdEncoding.DecodeString(publicKeyB64)
	if err != nil {
		return false, err
	}

	pub, err := x509.ParsePKIXPublicKey(keyBytes)
	if err != nil {
		return false, err
	}

	rsaKey, ok := pub.(*rsa.PublicKey)
	if !ok {
		return false, errors.New("not an RSA public key")
	}

	sigBytes, err := base64.StdEncoding.DecodeString(signatureB64)
	if err != nil {
		return false, err
	}

	hash := sha256.Sum256([]byte(data))
	err = rsa.VerifyPKCS1v15(rsaKey, crypto.SHA256, hash[:], sigBytes)
	return err == nil, nil
}
