package service

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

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

func TestUploadServiceSaveAndResolve(t *testing.T) {
	dir := t.TempDir()
	svc, err := NewUploadService(dir, 1024*1024)
	if err != nil {
		t.Fatalf("new upload service: %v", err)
	}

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

	fh := makeMultipartFileHeader(t, "test.png", pngBytes)
	urlPath, err := svc.SaveCover(fh)
	if err != nil {
		t.Fatalf("save valid png failed: %v", err)
	}
	if !strings.HasPrefix(urlPath, "/api/my-plan-step/uploads/") || !strings.HasSuffix(urlPath, ".png") {
		t.Fatalf("unexpected url: %s", urlPath)
	}

	filename := filepath.Base(urlPath)
	resolved, err := svc.ResolvePath(filename)
	if err != nil {
		t.Fatalf("resolve saved file failed: %v", err)
	}
	if _, err := os.Stat(resolved); err != nil {
		t.Fatalf("saved file missing: %v", err)
	}

	// 防路径穿越校验
	if _, err := svc.ResolvePath("../secret.txt"); err != ErrInvalidFilename {
		t.Fatalf("expected ErrInvalidFilename, got %v", err)
	}

	// 非图片类型拒绝
	txtHeader := makeMultipartFileHeader(t, "hack.png", []byte("plain text not an image"))
	if _, err := svc.SaveCover(txtHeader); err != ErrUnsupportedType {
		t.Fatalf("expected ErrUnsupportedType, got %v", err)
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
