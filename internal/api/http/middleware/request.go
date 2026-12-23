package middleware

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/url"
	"strconv"

	"github.com/gin-gonic/gin"
)

// RequireJSON answers 415 and returns false unless the request is application/json.
func RequireJSON(c *gin.Context) bool {
	contentType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || contentType != "application/json" {
		c.JSON(http.StatusUnsupportedMediaType, gin.H{"message": "Use application/json."})
		return false
	}
	return true
}

// DecodeBody reads a JSON body (16 KB at most, no unknown fields). On failure it answers and returns false.
func DecodeBody(c *gin.Context, input any) bool {
	if !RequireJSON(c) {
		return false
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16*1024)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid JSON, unsupported fields or request body too large."})
		return false
	}
	return true
}

// ParseID reads a positive 32-bit integer URL parameter. On failure it answers 400 and returns false.
func ParseID(c *gin.Context, name string) (int32, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 32)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": name + " must be a positive 32-bit integer."})
		return 0, false
	}
	return int32(id), true
}

// ParseCursor reads the optional ?cursor= id; nil means the first page. On failure it answers 400 and returns false.
func ParseCursor(c *gin.Context) (*int32, bool) {
	query, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid query string."})
		return nil, false
	}
	values, present := query["cursor"]
	if !present {
		return nil, true
	}
	id, err := strconv.ParseInt(values[0], 10, 32) // ParseQuery gives a present key at least one value
	if len(values) != 1 || err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "cursor must be a positive 32-bit integer."})
		return nil, false
	}
	cursor := int32(id)
	return &cursor, true
}
