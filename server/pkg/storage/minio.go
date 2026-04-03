package storage

import (
	"context"
	"fmt"
	"io"
	"sync"

	"cloudpan/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var (
	client   *minio.Client
	minOnce  sync.Once
	bucket   string
)

func GetMinIO() *minio.Client {
	minOnce.Do(func() {
		c := config.Get().MinIO
		bucket = c.Bucket
		var err error
		client, err = minio.New(c.Endpoint, &minio.Options{
			Creds:  credentials.NewStaticV4(c.AccessKey, c.SecretKey, ""),
			Secure: c.UseSSL,
		})
		if err != nil {
			panic("failed to connect minio: " + err.Error())
		}

		// 确保bucket存在
		ctx := context.Background()
		exists, err := client.BucketExists(ctx, bucket)
		if err != nil {
			panic("failed to check bucket: " + err.Error())
		}
		if !exists {
			if err := client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
				panic("failed to create bucket: " + err.Error())
			}
		}
	})
	return client
}

func Upload(ctx context.Context, objectKey string, reader io.Reader, size int64, contentType string) error {
	_, err := GetMinIO().PutObject(ctx, bucket, objectKey, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	return err
}

func Download(ctx context.Context, objectKey string) (*minio.Object, error) {
	return GetMinIO().GetObject(ctx, bucket, objectKey, minio.GetObjectOptions{})
}

func Delete(ctx context.Context, objectKey string) error {
	return GetMinIO().RemoveObject(ctx, bucket, objectKey, minio.RemoveObjectOptions{})
}

// ValidateHash 校验 hash 是否为合法的 32 位十六进制 MD5
func ValidateHash(hash string) bool {
	if len(hash) != 32 {
		return false
	}
	for _, c := range hash {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func GetObjectKey(hash string) string {
	// 按hash前两位分目录，避免单目录文件过多
	return fmt.Sprintf("%s/%s/%s", hash[:2], hash[2:4], hash)
}
