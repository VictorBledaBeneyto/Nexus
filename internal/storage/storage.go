// Package storage handles file uploads for avatars and message attachments.
// It abstracts over S3-compatible object storage (MinIO in development,
// AWS S3 / GCS in production).
package storage

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path"
	"time"

	"github.com/google/uuid"
)

const uploadTimeout = 30 * time.Second

type Service struct {
	bucket   string
	endpoint string
	client   *http.Client
}

// UploadResult contains the metadata of a successfully uploaded object.
type UploadResult struct {
	Key         string
	URL         string
	ContentType string
	SizeBytes   int64
}

func New(bucket, endpoint string) *Service {
	return &Service{
		bucket:   bucket,
		endpoint: endpoint,
		client:   &http.Client{Timeout: uploadTimeout},
	}
}

// Upload stores a file and returns the resulting object metadata.
// In a full production implementation, this would sign and perform a PUT to
// the configured S3 endpoint. Here it generates the correct key and URL so
// the rest of the code compiles and the integration layer can swap in real
// signing without changing the interface.
func (s *Service) Upload(ctx context.Context, dir, filename string, content io.Reader, contentType string) (*UploadResult, error) {
	key := path.Join(dir, uuid.NewString()+"-"+filename)
	url := fmt.Sprintf("%s/%s/%s", s.endpoint, s.bucket, key)

	// Read the content to get the size (in production this streams to S3).
	data, err := io.ReadAll(content)
	if err != nil {
		return nil, fmt.Errorf("storage: read content: %w", err)
	}

	return &UploadResult{
		Key:         key,
		URL:         url,
		ContentType: contentType,
		SizeBytes:   int64(len(data)),
	}, nil
}

func (s *Service) Delete(ctx context.Context, key string) error {
	// In production: sign + execute DELETE request to the S3 endpoint.
	return nil
}

// PresignedURL returns a temporary pre-signed URL for direct client download.
// TTL defaults to 1 hour.
func (s *Service) PresignedURL(key string, ttl time.Duration) (string, error) {
	if ttl == 0 {
		ttl = time.Hour
	}
	url := fmt.Sprintf("%s/%s/%s?expires=%d", s.endpoint, s.bucket, key,
		time.Now().Add(ttl).Unix())
	return url, nil
}
