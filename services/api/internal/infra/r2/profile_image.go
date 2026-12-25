package r2

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"kheun-Lift-backend-go/services/api/internal/domain/gateway"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// ProfileImageStore keeps one profile image per user in a Cloudflare R2 bucket (S3 API).
type ProfileImageStore struct {
	client    *s3.Client
	bucket    string
	publicURL string
	keySecret []byte
}

var _ gateway.ProfileImageStorage = (*ProfileImageStore)(nil)

func NewProfileImageStore(accountID, accessKeyID, secretAccessKey, bucket, publicURL, keySecret string) *ProfileImageStore {
	client := s3.New(s3.Options{
		Region:       "auto",
		BaseEndpoint: aws.String("https://" + accountID + ".r2.cloudflarestorage.com"),
		Credentials:  credentials.NewStaticCredentialsProvider(accessKeyID, secretAccessKey, ""),
	})
	return &ProfileImageStore{client: client, bucket: bucket, publicURL: strings.TrimRight(publicURL, "/"), keySecret: []byte(keySecret)}
}

// One fixed key per user: a new upload overwrites the old image, so nothing is left behind.
// The bucket is public, so the key is an HMAC of the id: nobody can guess the link of another user.
func (store *ProfileImageStore) key(userID int) string {
	mac := hmac.New(sha256.New, store.keySecret)
	mac.Write([]byte(strconv.Itoa(userID)))
	return "profile-images/" + hex.EncodeToString(mac.Sum(nil))
}

// Put uploads the image and returns its public URL.
func (store *ProfileImageStore) Put(ctx context.Context, userID int, contentType string, data []byte) (string, error) {
	key := store.key(userID)
	_, err := store.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      &store.bucket,
		Key:         &key,
		Body:        bytes.NewReader(data),
		ContentType: &contentType,
	})
	if err != nil {
		return "", err
	}
	// The key never changes, so the version query makes browsers load the new image.
	return fmt.Sprintf("%s/%s?v=%d", store.publicURL, key, time.Now().Unix()), nil
}

func (store *ProfileImageStore) Delete(ctx context.Context, userID int) error {
	key := store.key(userID)
	_, err := store.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &store.bucket, Key: &key})
	return err
}
