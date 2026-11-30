package storage

import(
	"fmt"
	"context"
	"encoding/json"
	"bytes"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type SupabaseStorage struct{
	ProjectUrl	string
	SecretKey	string
	Bucket		string
	client		*http.Client
}

func NewSupabaseStorage()(*SupabaseStorage, error){
	projectUrl := os.Getenv("SUPABASE_URL")
	secretKey := os.Getenv("SUPABASE_SECRET_KEY")
	bucket := os.Getenv("SUPABASE_BUCKET")

	if projectUrl == "" || secretKey == "" || bucket == "" {
		return nil, fmt.Errorf("Missing enviroment variables")
	}

	return &SupabaseStorage{
		ProjectUrl: strings.TrimRight(projectUrl, "/"),
		SecretKey: secretKey,
		Bucket: bucket,
		client: &http.Client{Timeout: 30 * time.Second},
	}, nil
}

type signedUploadResponse struct{
	URL	string `json:"url"`
	SignedURL string `json:"signedURL"`
}

func(s *SupabaseStorage) CreateSignedUploadURL(ctx context.Context, storagePath string)(string, error){
	parts := strings.Split(storagePath, "/")

	for i := range parts{
		parts[i] = url.PathEscape(parts[i]) 
	}

	escapedPath := strings.Join(parts, "/")
	escapedBucked := url.PathEscape(s.Bucket)

	endpoint := fmt.Sprintf(
		"%s/storage/v1/object/upload/sign/%s/%s",
		s.ProjectUrl,
		escapedBucked,
		escapedPath,
	)

	body := bytes.NewBufferString("{}")

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		body,
	)

	if err != nil {
		return "", err
	}

	req.Header.Set("apikey", s.SecretKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)

	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	responseBody, err := io.ReadAll(
		io.LimitReader(resp.Body, 1024 * 1024),
	)

	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK{
		return "", fmt.Errorf("%d %s", resp.StatusCode, string(responseBody))
	}

	var result signedUploadResponse

	if err := json.Unmarshal(responseBody, &result); err != nil {
		return "", err
	}

	signedURL := result.URL

	if signedURL == ""{
		return "", fmt.Errorf("supabese didnt return signedURL")
	}

	if strings.HasPrefix(signedURL, "/"){
		signedURL = s.ProjectUrl + "/storage/v1" + signedURL
	}

	return signedURL, nil
}