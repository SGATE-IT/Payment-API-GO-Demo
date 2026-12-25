// Package client 提供 GCCPay API 公共请求客户端。
//
// 封装了接口共用的安全处理流程：
//  1. 请求体 JSON 序列化
//  2. 使用商户私钥对请求体进行 RSA 签名，写入请求头 signature
//  3. 使用 AES 密钥对请求体加密，以 {"aesBuffer":"..."} 格式发送
//  4. 解析响应，当 code == "10000" 时使用 AES 密钥解密 data 字段
//  5. 使用平台公钥验证响应签名
//
// 文件上传接口使用 multipart/form-data，请求和响应 data 不使用 AES。
package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"payment_api_go_demo/config"
	"payment_api_go_demo/utils"
)

var (
	merchantKeyID      = config.MerchantKeyID
	merchantPrivateKey = config.MerchantPrivateKey
	platformPublicKey  = config.PlatformPublicKey
	aesKey             = config.AESKey
)

// apiResponse 通用响应结构
type apiResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// Post 发送加密并签名的 POST 请求，返回解密后的响应数据 JSON 字符串。
// 若业务失败（code != "10000"）则返回错误。
func Post(url string, requestBody any) (string, error) {
	bodyJSON, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	// 1. 构建请求头（含签名）
	headers, err := buildHeaders(string(bodyJSON))
	if err != nil {
		return "", fmt.Errorf("build headers: %w", err)
	}

	// 2. 加密请求体
	encrypted, err := utils.AESEncrypt(string(bodyJSON), aesKey)
	if err != nil {
		return "", fmt.Errorf("aes encrypt: %w", err)
	}

	envelope, _ := json.Marshal(map[string]string{"aesBuffer": encrypted})

	// 3. 发送请求
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(envelope))
	if err != nil {
		return "", err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("http post: %w", err)
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response body: %w", err)
	}

	fmt.Printf("[HTTP Status] %d\n", resp.StatusCode)
	fmt.Printf("[Raw Response] %s\n", rawBody)

	// 4. 处理响应
	return handleResponse(rawBody, resp.Header.Get("signature"))
}

// DownloadFile 下载对账文件并保存到本地目录，返回保存的文件路径。
func DownloadFile(url string, requestBody any, saveDir string) (string, error) {
	bodyJSON, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	headers, err := buildHeaders(string(bodyJSON))
	if err != nil {
		return "", fmt.Errorf("build headers: %w", err)
	}

	encrypted, err := utils.AESEncrypt(string(bodyJSON), aesKey)
	if err != nil {
		return "", fmt.Errorf("aes encrypt: %w", err)
	}

	envelope, _ := json.Marshal(map[string]string{"aesBuffer": encrypted})

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(envelope))
	if err != nil {
		return "", err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("http post: %w", err)
	}
	defer resp.Body.Close()

	fmt.Printf("[HTTP Status] %d\n", resp.StatusCode)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("unexpected http status: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read file body: %w", err)
	}

	mediaType := parseMediaType(resp.Header.Get("Content-Type"))
	if isJSONMediaType(mediaType) {
		if err := parseDownloadError(data); err != nil {
			return "", err
		}
		return "", fmt.Errorf("unexpected json response: %s", strings.TrimSpace(string(data)))
	}

	fileName := parseFileName(resp.Header.Get("Content-Disposition"))
	if fileName == "" && !isFileMediaType(mediaType) {
		if err := parseDownloadError(data); err != nil {
			return "", err
		}
		return "", fmt.Errorf("unexpected file response: content-type=%q, content-disposition=%q",
			resp.Header.Get("Content-Type"), resp.Header.Get("Content-Disposition"))
	}

	if len(data) == 0 {
		return "", fmt.Errorf("empty file response")
	}

	if fileName == "" {
		fileName = fmt.Sprintf("download_%d.xlsx", time.Now().UnixMilli())
	}

	if err := os.MkdirAll(saveDir, 0o755); err != nil {
		return "", fmt.Errorf("mkdir: %w", err)
	}

	savePath := filepath.Join(saveDir, fileName)
	if err := os.WriteFile(savePath, data, 0o644); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}

	fmt.Printf("[Download] Saved to: %s\n", savePath)
	return savePath, nil
}

// UploadFile 上传代付订单所需文件，返回响应 data 字段的 JSON 字符串。
//
// 文件上传接口使用 multipart/form-data，请求体和响应 data 均不使用 AES。
// 签名时 body 固定为空字符串 ""。
func UploadFile(url, merchantID, filePath, fileType, scene string) (string, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	if err := writer.WriteField("merchantId", merchantID); err != nil {
		return "", fmt.Errorf("write merchantId field: %w", err)
	}
	if err := writer.WriteField("type", fileType); err != nil {
		return "", fmt.Errorf("write type field: %w", err)
	}
	if err := writer.WriteField("scene", scene); err != nil {
		return "", fmt.Errorf("write scene field: %w", err)
	}

	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("open upload file: %w", err)
	}
	defer file.Close()

	contentType, err := detectUploadContentType(file, filePath)
	if err != nil {
		return "", fmt.Errorf("detect upload content type: %w", err)
	}

	partHeader := make(textproto.MIMEHeader)
	partHeader.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{
		"name":     "file",
		"filename": filepath.Base(filePath),
	}))
	partHeader.Set("Content-Type", contentType)

	part, err := writer.CreatePart(partHeader)
	if err != nil {
		return "", fmt.Errorf("create file field: %w", err)
	}
	if _, err := io.Copy(part, file); err != nil {
		return "", fmt.Errorf("copy upload file: %w", err)
	}
	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("close multipart writer: %w", err)
	}

	headers, err := buildUploadHeaders()
	if err != nil {
		return "", fmt.Errorf("build headers: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, url, body)
	if err != nil {
		return "", err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("http post: %w", err)
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response body: %w", err)
	}

	fmt.Printf("[HTTP Status] %d\n", resp.StatusCode)
	fmt.Printf("[Raw Response] %s\n", rawBody)

	return handlePlainResponse(rawBody)
}

func detectUploadContentType(file *os.File, filePath string) (string, error) {
	if contentType := mime.TypeByExtension(filepath.Ext(filePath)); contentType != "" {
		return contentType, nil
	}

	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return "", err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	if n == 0 {
		return "application/octet-stream", nil
	}
	return http.DetectContentType(buffer[:n]), nil
}

// buildHeaders 构建请求头：merchantKeyId、timeStamp、signature。
func buildHeaders(bodyJSON string) (map[string]string, error) {
	sig, err := utils.RSASign(bodyJSON, merchantPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("rsa sign: %w", err)
	}
	return map[string]string{
		"Content-Type":  "application/json",
		"merchantKeyId": merchantKeyID,
		"timeStamp":     strconv.FormatInt(time.Now().Unix(), 10),
		"signature":     sig,
	}, nil
}

// buildUploadHeaders 构建文件上传请求头；上传接口签名 body 固定为空字符串。
func buildUploadHeaders() (map[string]string, error) {
	sig, err := utils.RSASign("", merchantPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("rsa sign: %w", err)
	}
	return map[string]string{
		"merchantKeyId":    merchantKeyID,
		"timeStamp":        strconv.FormatInt(time.Now().Unix(), 10),
		"signature":        sig,
		"version":          "1.0",
		"content-language": "en-US",
	}, nil
}

// handleResponse 解密 data 字段并验证平台签名。
func handleResponse(rawBody []byte, respSignature string) (string, error) {
	var resp apiResponse
	if err := json.Unmarshal(rawBody, &resp); err != nil {
		return "", fmt.Errorf("unmarshal response: %w", err)
	}

	if resp.Code != 10000 {
		return "", fmt.Errorf("business error: code=%d, message=%s", resp.Code, resp.Message)
	}

	// 解密 data 字段（data 是 Base64 字符串，需去掉引号）
	var encryptedData string
	if err := json.Unmarshal(resp.Data, &encryptedData); err != nil {
		return "", fmt.Errorf("unmarshal data field: %w", err)
	}

	decrypted, err := utils.AESDecrypt(encryptedData, aesKey)
	if err != nil {
		return "", fmt.Errorf("aes decrypt: %w", err)
	}
	fmt.Printf("[Decrypted Data] %s\n", decrypted)

	// 验证平台签名
	if respSignature != "" {
		valid, err := utils.RSAVerify(decrypted, respSignature, platformPublicKey)
		if err != nil {
			fmt.Printf("[Signature Verify] ERROR: %v\n", err)
		} else {
			fmt.Printf("[Signature Verify] %s\n", map[bool]string{true: "SUCCESS", false: "FAILED"}[valid])
		}
	}

	return decrypted, nil
}

// handlePlainResponse 处理 data 未加密的响应。
func handlePlainResponse(rawBody []byte) (string, error) {
	var resp apiResponse
	if err := json.Unmarshal(rawBody, &resp); err != nil {
		return "", fmt.Errorf("unmarshal response: %w", err)
	}

	if resp.Code != 10000 {
		return "", fmt.Errorf("business error: code=%d, message=%s", resp.Code, resp.Message)
	}

	fmt.Printf("[Response Data] %s\n", resp.Data)
	return string(resp.Data), nil
}

func parseMediaType(contentType string) string {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	}
	return strings.ToLower(mediaType)
}

func isJSONMediaType(mediaType string) bool {
	return mediaType == "application/json" || strings.HasSuffix(mediaType, "+json")
}

func isFileMediaType(mediaType string) bool {
	return mediaType == "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" ||
		mediaType == "application/vnd.ms-excel" ||
		mediaType == "application/octet-stream"
}

func parseDownloadError(rawBody []byte) error {
	var resp apiResponse
	if err := json.Unmarshal(rawBody, &resp); err == nil && resp.Code != 0 {
		return fmt.Errorf("business error: code=%d, message=%s", resp.Code, resp.Message)
	}
	return nil
}

// parseFileName 从 Content-Disposition 响应头中解析安全文件名。
func parseFileName(contentDisposition string) string {
	if _, params, err := mime.ParseMediaType(contentDisposition); err == nil {
		if name := sanitizeFileName(params["filename"]); name != "" {
			return name
		}
	}
	re := regexp.MustCompile(`filename="?([^;"'\s]+)"?`)
	if m := re.FindStringSubmatch(contentDisposition); len(m) > 1 {
		return sanitizeFileName(m[1])
	}
	return ""
}

func sanitizeFileName(name string) string {
	cleaned := filepath.Base(strings.TrimSpace(name))
	if cleaned == "" || cleaned == "." || cleaned == ".." || cleaned == string(filepath.Separator) {
		return ""
	}
	return cleaned
}
