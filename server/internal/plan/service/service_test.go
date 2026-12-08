package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"hash/crc64"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"website/server/internal/plan/model"
)

func TestStringSliceJSONAndSQL(t *testing.T) {
	var nilSlice model.StringSlice
	b, err := json.Marshal(nilSlice)
	if err != nil {
		t.Fatalf("marshal nil slice: %v", err)
	}
	if string(b) != "[]" {
		t.Fatalf("expected [], got %s", string(b))
	}

	val, err := model.StringSlice{"红叶季", "人文"}.Value()
	if err != nil {
		t.Fatalf("value error: %v", err)
	}

	var scanned model.StringSlice
	if err := scanned.Scan(val); err != nil {
		t.Fatalf("scan error: %v", err)
	}
	if len(scanned) != 2 || scanned[0] != "红叶季" || scanned[1] != "人文" {
		t.Fatalf("unexpected scanned slice: %#v", scanned)
	}
}

func TestUploadServiceSaveCoverToTencentCOSAndCDN(t *testing.T) {
	// 1x1 合法 PNG 字节
	pngBytes := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4,
		0x89, 0x00, 0x00, 0x00, 0x0A, 0x49, 0x44, 0x41,
		0x54, 0x78, 0x9C, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0D, 0x0A, 0x2D, 0xB4, 0x00,
		0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE,
		0x42, 0x60, 0x82,
	}

	var (
		requestCount atomic.Int32
		gotMethod    string
		gotPath      string
		gotAuth      string
		gotCT        string
		gotCC        string
		gotBody      []byte
	)

	crcTable := crc64.MakeTable(crc64.ECMA)
	mockCOS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount.Add(1)
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotCT = r.Header.Get("Content-Type")
		gotCC = r.Header.Get("Cache-Control")
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read mock cos body: %v", err)
		}
		gotBody = body
		w.Header().Set("x-cos-hash-crc64ecma", strconv.FormatUint(crc64.Checksum(body, crcTable), 10))
		w.WriteHeader(http.StatusOK)
	}))
	defer mockCOS.Close()

	svc, err := NewUploadService(UploadConfig{
		BucketURL:  mockCOS.URL,
		CDNBaseURL: "https://cdn.example.com/",
		SecretID:   "test-secret-id",
		SecretKey:  "test-secret-key",
		KeyPrefix:  "/plan/covers/",
		MaxBytes:   1024,
	})
	if err != nil {
		t.Fatalf("new upload service: %v", err)
	}
	svc.now = func() time.Time {
		return time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC)
	}

	fh := makeMultipartFileHeader(t, "test.png", pngBytes)
	cdnURL, err := svc.SaveCover(context.Background(), fh)
	if err != nil {
		t.Fatalf("save valid png failed: %v", err)
	}

	expectedPrefix := "https://cdn.example.com/plan/covers/2026/12/"
	if !strings.HasPrefix(cdnURL, expectedPrefix) || !strings.HasSuffix(cdnURL, ".png") {
		t.Fatalf("unexpected cdn url: %s", cdnURL)
	}
	if requestCount.Load() != 1 {
		t.Fatalf("expected 1 cos put request, got %d", requestCount.Load())
	}
	if gotMethod != http.MethodPut {
		t.Fatalf("expected PUT method, got %s", gotMethod)
	}
	if gotPath != "/"+strings.TrimPrefix(cdnURL, "https://cdn.example.com/") {
		t.Fatalf("cos object path %q does not match cdn url %q", gotPath, cdnURL)
	}
	if !strings.Contains(gotAuth, "q-sign-algorithm=sha1") || !strings.Contains(gotAuth, "q-ak=test-secret-id") {
		t.Fatalf("missing tencent cos authorization signature: %q", gotAuth)
	}
	if gotCT != "image/png" {
		t.Fatalf("expected Content-Type image/png, got %q", gotCT)
	}
	if gotCC != coverCacheControl {
		t.Fatalf("expected Cache-Control %q, got %q", coverCacheControl, gotCC)
	}
	if !bytes.Equal(gotBody, pngBytes) {
		t.Fatalf("uploaded payload mismatch: got %d bytes, want %d bytes", len(gotBody), len(pngBytes))
	}

	// 非图片类型拒绝且不触发 COS 上传
	txtHeader := makeMultipartFileHeader(t, "hack.png", []byte("plain text not an image"))
	if _, err := svc.SaveCover(context.Background(), txtHeader); !errors.Is(err, ErrUnsupportedType) {
		t.Fatalf("expected ErrUnsupportedType, got %v", err)
	}
	if requestCount.Load() != 1 {
		t.Fatalf("invalid file should not trigger cos upload, got %d requests", requestCount.Load())
	}

	// 超过大小限制拒绝且不触发 COS 上传
	bigBytes := append(append([]byte{}, pngBytes...), make([]byte, 2048)...)
	bigHeader := makeMultipartFileHeader(t, "big.png", bigBytes)
	if _, err := svc.SaveCover(context.Background(), bigHeader); !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("expected ErrFileTooLarge, got %v", err)
	}
	if requestCount.Load() != 1 {
		t.Fatalf("oversized file should not trigger cos upload, got %d requests", requestCount.Load())
	}
}

func TestUploadServiceFallbackBucketURLAndErrors(t *testing.T) {
	pngBytes := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4,
		0x89, 0x00, 0x00, 0x00, 0x0A, 0x49, 0x44, 0x41,
		0x54, 0x78, 0x9C, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0D, 0x0A, 0x2D, 0xB4, 0x00,
		0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE,
		0x42, 0x60, 0x82,
	}

	// 1. 留空 CDNBaseURL 时回退使用 BucketURL
	crcTable := crc64.MakeTable(crc64.ECMA)
	okCOS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("x-cos-hash-crc64ecma", strconv.FormatUint(crc64.Checksum(body, crcTable), 10))
		w.WriteHeader(http.StatusOK)
	}))
	defer okCOS.Close()

	svc, err := NewUploadService(UploadConfig{
		BucketURL: okCOS.URL,
		SecretID:  "ak",
		SecretKey: "sk",
	})
	if err != nil {
		t.Fatalf("new upload service without cdn url: %v", err)
	}
	u, err := svc.SaveCover(context.Background(), makeMultipartFileHeader(t, "ok.png", pngBytes))
	if err != nil {
		t.Fatalf("save cover failed: %v", err)
	}
	if !strings.HasPrefix(u, okCOS.URL+"/") {
		t.Fatalf("expected url prefixed with bucket url %q, got %q", okCOS.URL, u)
	}

	// 2. COS 返回失败状态码时返回错误
	errCOS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`<Error><Code>AccessDenied</Code><Message>Access Denied</Message></Error>`))
	}))
	defer errCOS.Close()

	errSvc, err := NewUploadService(UploadConfig{
		BucketURL:  errCOS.URL,
		CDNBaseURL: "https://cdn.example.com",
		SecretID:   "ak",
		SecretKey:  "sk",
	})
	if err != nil {
		t.Fatalf("new upload service for error case: %v", err)
	}
	if _, err := errSvc.SaveCover(context.Background(), makeMultipartFileHeader(t, "fail.png", pngBytes)); err == nil {
		t.Fatalf("expected error when cos returns 403")
	}

	// 3. 校验必填参数
	cases := []UploadConfig{
		{SecretID: "ak", SecretKey: "sk"},
		{BucketURL: "not-a-url", SecretID: "ak", SecretKey: "sk"},
		{BucketURL: okCOS.URL, SecretID: "", SecretKey: "sk"},
		{BucketURL: okCOS.URL, SecretID: "ak", SecretKey: ""},
		{BucketURL: okCOS.URL, CDNBaseURL: "cdn.example.com", SecretID: "ak", SecretKey: "sk"},
	}
	for i, tc := range cases {
		if _, err := NewUploadService(tc); err == nil {
			t.Fatalf("case %d: expected error for invalid upload config %+v", i, tc)
		}
	}
}

func TestComputeTencentSig(t *testing.T) {
	sig := ComputeTencentSig(
		"/ws/geocoder/v1",
		map[string]string{
			"location": "28.7033487,115.8660847",
			"key":      "5Q5BZ-5EVWJ-SN5F3-K6QBZ-B3FAO-*****",
		},
		"SWvT26ypwq5Nwb5RvS8cLi6NSoH8HlJX",
	)
	if len(sig) != 32 {
		t.Fatalf("expected 32 hex chars, got %d (%s)", len(sig), sig)
	}
}

func makeMultipartFileHeader(t *testing.T, filename string, content []byte) *multipart.FileHeader {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("write part: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	if err := req.ParseMultipartForm(10 << 20); err != nil {
		t.Fatalf("parse multipart: %v", err)
	}
	_, fh, err := req.FormFile("file")
	if err != nil {
		t.Fatalf("get form file: %v", err)
	}
	return fh
}
