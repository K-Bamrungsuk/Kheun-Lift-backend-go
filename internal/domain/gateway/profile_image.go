package gateway

import "context"

type ProfileImageStorage interface {
	// Put stores the image and returns its public URL.
	Put(ctx context.Context, userID int, contentType string, data []byte) (string, error)
	Delete(ctx context.Context, userID int) error
}
