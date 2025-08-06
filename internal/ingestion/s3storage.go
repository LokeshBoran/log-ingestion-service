package ingestion

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"

	"github.com/LokeshBoran/log-ingestion-service/internal/models"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
)

// LogStorage defines the interface for storing logs.
type LogStorage interface {
	Store([]models.LogRecord) error
}

// S3LogStorage stores logs in AWS S3.
type S3LogStorage struct {
	bucket string
	client *s3.S3
}

// NewS3LogStorage creates a new S3LogStorage instance.
func NewS3LogStorage(bucket, region, accessKey, secretKey string) *S3LogStorage {
	sess := session.Must(session.NewSession(&aws.Config{
		Region:      aws.String(region),
		Credentials: credentials.NewStaticCredentials(accessKey, secretKey, ""),
	}))
	return &S3LogStorage{
		bucket: bucket,
		client: s3.New(sess),
	}
}

// Store serializes and uploads logs to S3 with a timestamped key.
func (s *S3LogStorage) Store(logs []models.LogRecord) error {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(logs); err != nil {
		return err
	}

	key := fmt.Sprintf("logs/%s.json", time.Now().UTC().Format("20060102_150405"))
	_, err := s.client.PutObject(&s3.PutObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
		Body:   bytes.NewReader(buf.Bytes()),
	})
	return err
}
