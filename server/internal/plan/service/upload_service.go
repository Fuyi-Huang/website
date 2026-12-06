package service

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

var (
	ErrFileTooLarge    = errors.New("file exceeds max upload size")
	ErrUnsupportedType = errors.New("only jpg/png/webp/gif images are allowed")
	ErrInvalidFilename = errors.New("invalid filename")
)

var allowedImageExt = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

type UploadService struct {
	uploadDir string
	maxBytes  int64
}

func NewUploadService(uploadDir string, maxBytes int64) (*UploadService, error) {
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}
	return &UploadService{
		uploadDir: uploadDir,
		maxBytes:  maxBytes,
	}, nil
}

func (s *UploadService) SaveCover(fh *multipart.FileHeader) (string, error) {
	if fh.Size > s.maxBytes {
		return "", ErrFileTooLarge
	}

	src, err := fh.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	// 读取完整内容（受限于 maxBytes + 1，防止伪造 Content-Length）
	data, err := io.ReadAll(io.LimitReader(src, s.maxBytes+1))
	if err != nil {
		return "", err
	}
	if int64(len(data)) > s.maxBytes {
		return "", ErrFileTooLarge
	}

	contentType := http.DetectContentType(data)
	ext, ok := allowedImageExt[contentType]
	if !ok {
		return "", ErrUnsupportedType
	}

	filename := uuid.NewString() + ext
	dstPath := filepath.Join(s.uploadDir, filename)
	if err := os.WriteFile(dstPath, data, 0o644); err != nil {
		return "", err
	}

	return "/api/my-plan-step/uploads/" + filename, nil
}

func (s *UploadService) ResolvePath(filename string) (string, error) {
	clean := filepath.Base(filename)
	if clean == "." || clean == ".." || clean != filename || strings.ContainsAny(clean, `/\`) {
		return "", ErrInvalidFilename
	}
	fullPath := filepath.Join(s.uploadDir, clean)
	if _, err := os.Stat(fullPath); err != nil {
		return "", err
	}
	return fullPath, nil
}
