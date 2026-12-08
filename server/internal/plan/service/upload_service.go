package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/tencentyun/cos-go-sdk-v5"
)

var (
	ErrFileTooLarge    = errors.New("file exceeds max upload size")
	ErrUnsupportedType = errors.New("only jpg/png/webp/gif images are allowed")
)

var allowedImageExt = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

const (
	defaultMaxUploadBytes = 5 << 20
	defaultUploadTimeout  = 15 * time.Second
	coverCacheControl     = "public, max-age=31536000, immutable"
)

// UploadConfig configures Tencent Cloud COS storage and CDN delivery for uploaded images.
type UploadConfig struct {
	BucketURL  string
	CDNBaseURL string
	SecretID   string
	SecretKey  string
	KeyPrefix  string
	MaxBytes   int64
	Timeout    time.Duration
	HTTPClient *http.Client
}

type UploadService struct {
	client     *cos.Client
	cdnBaseURL string
	keyPrefix  string
	maxBytes   int64
	now        func() time.Time
}

func NewUploadService(cfg UploadConfig) (*UploadService, error) {
	bucketRaw := strings.TrimSpace(cfg.BucketURL)
	if bucketRaw == "" {
		return nil, errors.New("tencent cos bucket_url is required")
	}
	bucketURL, err := parseHTTPURL(bucketRaw)
	if err != nil {
		return nil, fmt.Errorf("invalid tencent cos bucket_url: %w", err)
	}

	secretID := strings.TrimSpace(cfg.SecretID)
	secretKey := strings.TrimSpace(cfg.SecretKey)
	if secretID == "" || secretKey == "" {
		return nil, errors.New("tencent cos secret_id and secret_key are required")
	}

	cdnRaw := strings.TrimSpace(cfg.CDNBaseURL)
	if cdnRaw == "" {
		cdnRaw = bucketRaw
	} else if _, err := parseHTTPURL(cdnRaw); err != nil {
		return nil, fmt.Errorf("invalid tencent cdn_base_url: %w", err)
	}
	cdnBaseURL := strings.TrimRight(cdnRaw, "/")

	maxBytes := cfg.MaxBytes
	if maxBytes <= 0 {
		maxBytes = defaultMaxUploadBytes
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultUploadTimeout
	}

	var baseTransport http.RoundTripper
	if cfg.HTTPClient != nil {
		baseTransport = cfg.HTTPClient.Transport
		if cfg.HTTPClient.Timeout > 0 {
			timeout = cfg.HTTPClient.Timeout
		}
	}

	httpClient := &http.Client{
		Timeout: timeout,
		Transport: &cos.AuthorizationTransport{
			SecretID:  secretID,
			SecretKey: secretKey,
			Transport: baseTransport,
		},
	}

	client := cos.NewClient(&cos.BaseURL{BucketURL: bucketURL}, httpClient)

	return &UploadService{
		client:     client,
		cdnBaseURL: cdnBaseURL,
		keyPrefix:  strings.Trim(strings.TrimSpace(cfg.KeyPrefix), "/"),
		maxBytes:   maxBytes,
		now:        time.Now,
	}, nil
}

func (s *UploadService) SaveCover(ctx context.Context, fh *multipart.FileHeader) (string, error) {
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

	objectKey := s.buildObjectKey(uuid.NewString() + ext)
	opts := &cos.ObjectPutOptions{
		ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{
			ContentType:   contentType,
			ContentLength: int64(len(data)),
			CacheControl:  coverCacheControl,
		},
	}

	if _, err := s.client.Object.Put(ctx, objectKey, bytes.NewReader(data), opts); err != nil {
		return "", fmt.Errorf("upload cover to tencent cos: %w", err)
	}

	return s.cdnBaseURL + "/" + objectKey, nil
}

func (s *UploadService) buildObjectKey(filename string) string {
	dateDir := s.now().UTC().Format("2006/01")
	if s.keyPrefix == "" {
		return path.Join(dateDir, filename)
	}
	return path.Join(s.keyPrefix, dateDir, filename)
}

func parseHTTPURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("must be a valid http(s) url, got %q", raw)
	}
	return u, nil
}
