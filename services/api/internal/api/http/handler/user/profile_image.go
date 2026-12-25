package user

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"kheun-Lift-backend-go/services/api/internal/api/http/middleware"
	"kheun-Lift-backend-go/services/api/internal/domain/errs"

	"github.com/gin-gonic/gin"
)

const maxProfileImageSize = 2 << 20 // 2 MB

// UploadProfileImage takes a multipart file in the "profileImage" field.
func (handler *Handler) UploadProfileImage(c *gin.Context) {
	session, ok := middleware.SessionFromContext(c.Request.Context())
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Please login."})
		return
	}

	// Server-wide 10s read / 15s write is too short for a 2 MB photo on a slow phone plus the R2 call.
	responseController := http.NewResponseController(c.Writer)
	if err := errors.Join(
		responseController.SetReadDeadline(time.Now().Add(60*time.Second)),
		responseController.SetWriteDeadline(time.Now().Add(90*time.Second)),
	); err != nil {
		log.Printf("Extend upload deadlines failed: %v", err)
	}

	// Extra 4 KB is room for the multipart headers around the file.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxProfileImageSize+4096)
	file, _, err := c.Request.FormFile("profileImage")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Send one image up to 2 MB in the profileImage field."})
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil || len(data) > maxProfileImageSize {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Send one image up to 2 MB in the profileImage field."})
		return
	}

	// Check the bytes, not the file name, so only real images reach the public bucket.
	contentType := http.DetectContentType(data)
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/webp" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Profile image must be JPEG, PNG or WebP."})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	user, err := handler.userUsecase.UploadProfileImage(ctx, session.User.ID, contentType, data)
	var storageError *errs.ProfileImageStorageError
	switch {
	case errors.As(err, &storageError):
		log.Printf("Upload profile image failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to upload profile image."})
		return
	case errors.Is(err, errs.ErrUserNotFound):
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Session is invalid. Please login."})
		return
	case err != nil:
		log.Printf("Save profile image failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to update user."})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile image uploaded.", "data": newUserResponse(user)})
}

func (handler *Handler) DeleteProfileImage(c *gin.Context) {
	session, ok := middleware.SessionFromContext(c.Request.Context())
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Please login."})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	err := handler.userUsecase.DeleteProfileImage(ctx, session.User.ID)
	var storageError *errs.ProfileImageStorageError
	switch {
	case errors.As(err, &storageError):
		log.Printf("Delete profile image failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to delete profile image."})
		return
	case errors.Is(err, errs.ErrUserNotFound):
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Session is invalid. Please login."})
		return
	case err != nil:
		log.Printf("Clear profile image failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Unable to delete profile image."})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile image deleted."})
}
