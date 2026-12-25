// Package config 提供 GCCPay API 接入所需的商户配置常量。
//
// 接入前请将以下配置替换为实际商户信息：
//   - MerchantID        : 商户号，由平台分配
//   - MerchantKeyID     : 密钥ID，由平台分配
//   - MerchantPrivateKey: 商户 RSA 私钥（PKCS8 格式，Base64 编码），用于对请求报文签名
//   - PlatformPublicKey : 平台 RSA 公钥（X509 格式，Base64 编码），用于验证响应签名
//   - AESKey            : AES 密钥（32 位十六进制字符串），用于报文体加解密
//   - APIHost           : API Host，使用时按接口路径拼接完整 URL
package config

const (
	// MerchantID 商户号
	MerchantID = ""

	// MerchantKeyID 密钥ID
	MerchantKeyID = ""

	// MerchantPrivateKey 商户 RSA 私钥（PKCS8 格式，Base64 编码，无 PEM 头尾）
	// 用途：对每次请求报文进行 SHA256withRSA 签名，放入请求头 signature
	MerchantPrivateKey = ""

	// PlatformPublicKey 平台 RSA 公钥（X509 格式，Base64 编码，无 PEM 头尾）
	// 用途：验证平台响应报文的签名，确保数据来源可信
	PlatformPublicKey = ""

	// AESKey AES 密钥（平台提供的 32 位十六进制字符串）
	// 用途：使用 AES/CBC/PKCS7Padding 对请求体加密，对响应体 data 字段解密
	AESKey = ""

	// APIHost API Host（开发环境）
	APIHost = "https://api-dev.gccpay.cn"
)
