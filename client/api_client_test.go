package client

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"payment_api_go_demo/utils"
)

func setupTestCredentials(t *testing.T) string {
	t.Helper()

	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate test rsa key: %v", err)
	}
	privBytes, err := x509.MarshalPKCS8PrivateKey(privKey)
	if err != nil {
		t.Fatalf("marshal test private key: %v", err)
	}
	pubBytes, err := x509.MarshalPKIXPublicKey(&privKey.PublicKey)
	if err != nil {
		t.Fatalf("marshal test public key: %v", err)
	}

	origKeyID := merchantKeyID
	origPrivKey := merchantPrivateKey
	origPubKey := platformPublicKey
	origAESKey := aesKey

	merchantKeyID = "test-key-id"
	merchantPrivateKey = base64.StdEncoding.EncodeToString(privBytes)
	platformPublicKey = base64.StdEncoding.EncodeToString(pubBytes)
	aesKey = "0123456789abcdef0123456789abcdef"

	t.Cleanup(func() {
		merchantKeyID = origKeyID
		merchantPrivateKey = origPrivKey
		platformPublicKey = origPubKey
		aesKey = origAESKey
	})

	return "TEST_MERCHANT_ID"
}

func TestUploadFileUsesMultipartAndSignsEmptyBody(t *testing.T) {
	testMerchantID := setupTestCredentials(t)
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "identity.jpg")
	if err := os.WriteFile(filePath, []byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 'J', 'F', 'I', 'F'}, 0o644); err != nil {
		t.Fatalf("write temp upload file: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s, want POST", r.Method)
		}
		if got := r.Header.Get("Content-Type"); !strings.HasPrefix(got, "multipart/form-data") {
			t.Fatalf("Content-Type = %q, want multipart/form-data", got)
		}
		if got := r.Header.Get("merchantKeyId"); got != merchantKeyID {
			t.Fatalf("merchantKeyId = %q, want %q", got, merchantKeyID)
		}
		if got := r.Header.Get("version"); got != "1.0" {
			t.Fatalf("version = %q, want 1.0", got)
		}

		valid, err := utils.RSAVerify("", r.Header.Get("signature"), platformPublicKey)
		if err != nil {
			t.Fatalf("verify empty-body signature: %v", err)
		}
		if !valid {
			t.Fatal("signature did not verify for empty body")
		}

		if err := r.ParseMultipartForm(2 << 20); err != nil {
			t.Fatalf("parse multipart form: %v", err)
		}
		if got := r.FormValue("merchantId"); got != testMerchantID {
			t.Fatalf("merchantId = %q, want %q", got, testMerchantID)
		}
		if got := r.FormValue("type"); got != "images" {
			t.Fatalf("type = %q, want images", got)
		}
		if got := r.FormValue("scene"); got != "customer" {
			t.Fatalf("scene = %q, want customer", got)
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			t.Fatalf("read form file: %v", err)
		}
		defer file.Close()
		if header.Filename != "identity.jpg" {
			t.Fatalf("filename = %q, want identity.jpg", header.Filename)
		}
		if got := header.Header.Get("Content-Type"); got != "image/jpeg" {
			t.Fatalf("file Content-Type = %q, want image/jpeg", got)
		}

		_ = json.NewEncoder(w).Encode(map[string]any{
			"code":    10000,
			"message": "success",
			"data": map[string]string{
				"path": "images/customer/20250926/demo.txt",
			},
			"success": true,
		})
	}))
	defer server.Close()

	got, err := UploadFile(server.URL, testMerchantID, filePath, "images", "customer")
	if err != nil {
		t.Fatalf("UploadFile returned error: %v", err)
	}
	if got != `{"path":"images/customer/20250926/demo.txt"}` {
		t.Fatalf("UploadFile data = %s", got)
	}
}

func TestDownloadFileRejectsJSONErrorWithoutWritingFile(t *testing.T) {
	testMerchantID := setupTestCredentials(t)
	saveDir := t.TempDir()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"code":90005,"message":"IP address is not allowed","data":null,"success":false}`))
	}))
	defer server.Close()

	_, err := DownloadFile(server.URL, map[string]string{"merchantId": testMerchantID}, saveDir)
	if err == nil {
		t.Fatal("expected error for JSON rejection response, got nil")
	}
	if !strings.Contains(err.Error(), "code=90005") {
		t.Fatalf("error = %q, want business code 90005", err.Error())
	}
	entries, readErr := os.ReadDir(saveDir)
	if readErr != nil {
		t.Fatalf("read saveDir: %v", readErr)
	}
	if len(entries) != 0 {
		t.Fatalf("expected no files written, found %d", len(entries))
	}
}

func TestDownloadFileRejectsUnexpectedContentTypeWithoutWritingFile(t *testing.T) {
	testMerchantID := setupTestCredentials(t)
	saveDir := t.TempDir()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("<html>gateway error</html>"))
	}))
	defer server.Close()

	_, err := DownloadFile(server.URL, map[string]string{"merchantId": testMerchantID}, saveDir)
	if err == nil {
		t.Fatal("expected error for unexpected Content-Type, got nil")
	}
	entries, readErr := os.ReadDir(saveDir)
	if readErr != nil {
		t.Fatalf("read saveDir: %v", readErr)
	}
	if len(entries) != 0 {
		t.Fatalf("expected no files written, found %d", len(entries))
	}
}

func TestDownloadFileSavesValidSpreadsheet(t *testing.T) {
	testMerchantID := setupTestCredentials(t)
	saveDir := t.TempDir()
	wantBytes := []byte{'P', 'K', 3, 4, 0, 8, 1, 2}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		w.Header().Set("Content-Disposition", `attachment; filename="settle_MER123_20260324.xlsx"`)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(wantBytes)
	}))
	defer server.Close()

	gotPath, err := DownloadFile(server.URL, map[string]string{"merchantId": testMerchantID}, saveDir)
	if err != nil {
		t.Fatalf("DownloadFile returned error: %v", err)
	}
	wantPath := filepath.Join(saveDir, "settle_MER123_20260324.xlsx")
	if gotPath != wantPath {
		t.Fatalf("savePath = %q, want %q", gotPath, wantPath)
	}
	gotBytes, err := os.ReadFile(gotPath)
	if err != nil {
		t.Fatalf("read saved file: %v", err)
	}
	if string(gotBytes) != string(wantBytes) {
		t.Fatalf("saved bytes = %v, want %v", gotBytes, wantBytes)
	}
}
