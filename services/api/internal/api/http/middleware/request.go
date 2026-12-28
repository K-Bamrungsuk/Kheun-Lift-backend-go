package middleware

import (
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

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

// ParseQueryInt reads an optional positive 32-bit integer from the query string; nil means absent. On failure it answers 400 and returns false.
func ParseQueryInt(c *gin.Context, name string) (*int32, bool) {
	query, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid query string."})
		return nil, false
	}
	values, present := query[name]
	if !present {
		return nil, true
	}
	number, err := strconv.ParseInt(values[0], 10, 32) // ParseQuery gives a present key at least one value
	if len(values) != 1 || err != nil || number <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": name + " must be a positive 32-bit integer."})
		return nil, false
	}
	value := int32(number)
	return &value, true
}

// ParsePage reads the page query, 1 when absent. On failure it answers 400 and returns false.
// It also rejects a malformed query string, which c.Query would silently drop.
func ParsePage(c *gin.Context) (int32, bool) {
	page, ok := ParseQueryInt(c, "page")
	if !ok || page == nil {
		return 1, ok
	}
	return *page, true
}

// ParseQueryOption reads an optional query value that must be one of options; nil means absent. On failure it answers 400 and returns false.
func ParseQueryOption(c *gin.Context, name string, options ...string) (*string, bool) {
	value, present := c.GetQuery(name)
	if !present {
		return nil, true
	}
	if !slices.Contains(options, value) {
		c.JSON(http.StatusBadRequest, gin.H{"message": name + " must be one of: " + strings.Join(options, ", ") + "."})
		return nil, false
	}
	return &value, true
}

const maxSearchLength = 100

// ParseSearch reads the optional search query, trimmed; "" means no search. On failure it answers 400 and returns false.
func ParseSearch(c *gin.Context) (string, bool) {
	search := strings.TrimSpace(c.Query("search"))
	// Postgres rejects invalid UTF-8 and NUL bytes, which would surface as a 500.
	if !utf8.ValidString(search) || strings.ContainsRune(search, 0) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "search must be valid text."})
		return "", false
	}
	if utf8.RuneCountInString(search) > maxSearchLength {
		c.JSON(http.StatusBadRequest, gin.H{"message": fmt.Sprintf("search must be at most %d characters.", maxSearchLength)})
		return "", false
	}
	return search, true
}
