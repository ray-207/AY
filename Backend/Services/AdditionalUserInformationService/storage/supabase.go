package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type SupabaseStorage struct {
	ProjectUrl string
	SecretKey  string
	Bucket     string
	client     *http.Client
}

func NewSupabaseStorage() (*SupabaseStorage, error) {
	projectUrl := os.Getenv("SUPABASE_URL")
	secretKey := os.Getenv("SUPABASE_SECRET_KEY")
	bucket := os.Getenv("ADDITIONAL_USER_SUPABASE_BUCKET")
	if bucket == "" {
		bucket = os.Getenv("SUPABASE_BUCKET")
	}

	if projectUrl == "" || secretKey == "" || bucket == "" {
		return nil, fmt.Errorf("missing environment variables")
	}
	return &SupabaseStorage{
		ProjectUrl: strings.TrimRight(projectUrl, "/"),
		SecretKey:  secretKey,
		Bucket:     bucket,
		client:     &http.Client{Timeout: 30 * time.Second},
	}, nil
}

func escapePath(storagePath string) string {
	parts := strings.Split(strings.Trim(storagePath, "/"), "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return strings.Join(parts, "/")
}

func (s *SupabaseStorage) objectEndpoint(prefix, storagePath string) string {
	return fmt.Sprintf(
		"%s/storage/v1/%s/%s/%s",
		s.ProjectUrl,
		prefix,
		url.PathEscape(s.Bucket),
		escapePath(storagePath),
	)
}

func (s *SupabaseStorage) do(req *http.Request) (int, []byte, error) {
	req.Header.Set("apikey", s.SecretKey)
	if req.Body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if err != nil {
		return 0, nil, err
	}
	return resp.StatusCode, body, nil
}

type signedUploadResponse struct {
	URL       string `json:"url"`
	SignedURL string `json:"signedURL"`
}

func (s *SupabaseStorage) CreateSignedUploadURL(ctx context.Context, storagePath string) (string, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		s.objectEndpoint("object/upload/sign", storagePath),
		bytes.NewBufferString("{}"),
	)
	if err != nil {
		return "", err
	}

	code, body, err := s.do(req)
	if err != nil {
		return "", err
	}
	if code != http.StatusOK {
		return "", fmt.Errorf("%d %s", code, string(body))
	}

	var result signedUploadResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	signedURL := result.URL
	if signedURL == "" {
		signedURL = result.SignedURL
	}
	if signedURL == "" {
		return "", fmt.Errorf("supabase didnt return signedURL")
	}
	if strings.HasPrefix(signedURL, "/") {
		signedURL = s.ProjectUrl + "/storage/v1" + signedURL
	}
	return signedURL, nil
}

func (s *SupabaseStorage) ObjectExists(ctx context.Context, storagePath string) (bool, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		s.objectEndpoint("object/info", storagePath),
		nil,
	)
	if err != nil {
		return false, err
	}

	code, body, err := s.do(req)
	if err != nil {
		return false, err
	}
	switch code {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound, http.StatusBadRequest:
		return false, nil
	default:
		return false, fmt.Errorf("%d %s", code, string(body))
	}
}

func (s *SupabaseStorage) DeleteObjects(ctx context.Context, storagePaths ...string) error {
	paths := make([]string, 0, len(storagePaths))
	for _, p := range storagePaths {
		p = strings.Trim(p, "/")
		if p != "" {
			paths = append(paths, p)
		}
	}
	if len(paths) == 0 {
		return nil
	}

	payload, err := json.Marshal(map[string][]string{"prefixes": paths})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodDelete,
		fmt.Sprintf("%s/storage/v1/object/%s", s.ProjectUrl, url.PathEscape(s.Bucket)),
		bytes.NewReader(payload),
	)
	if err != nil {
		return err
	}

	code, body, err := s.do(req)
	if err != nil {
		return err
	}
	if code != http.StatusOK {
		return fmt.Errorf("%d %s", code, string(body))
	}
	return nil
}
func (s *SupabaseStorage) PublicURL(storagePath string) string {
	if storagePath == "" {
		return ""
	}
	return s.objectEndpoint("object/public", storagePath)
}