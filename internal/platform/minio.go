package platform

import (
	"context"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/Ashrjz/mlpipe/internal/config"
)

type MinIO struct {
	Client *minio.Client
	bucket string
}

// NewMinIO never contacts the server. MINIO_ENDPOINT must be host:port
// with no http:// prefix.
func NewMinIO(cfg config.Config) (*MinIO, error) {
	c, err := minio.New(cfg.MinIOEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinIOAccessKey, cfg.MinIOSecretKey, ""),
		Secure: cfg.MinIOUseSSL,
	})
	if err != nil {
		return nil, err
	}
	return &MinIO{Client: c, bucket: cfg.MinIOBucket}, nil
}

// Ping checks reachability and credentials. A missing bucket is not an
// error, because bucket creation comes in Stage 2.
func (m *MinIO) Ping(ctx context.Context) error {
	_, err := m.Client.BucketExists(ctx, m.bucket)
	return err
}
