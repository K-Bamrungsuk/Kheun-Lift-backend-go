package middleware

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CORS lets the Next app (allowedOrigin) call this API with cookies.
func CORS(allowedOrigin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Vary: Origin keeps caches from reusing one origin's CORS headers for another.
		c.Header("Vary", "Origin")
		if c.GetHeader("Origin") == allowedOrigin {
			c.Header("Access-Control-Allow-Origin", allowedOrigin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Expose-Headers", "Retry-After")
			if c.Request.Method == http.MethodOptions { // preflight
				c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
				c.Header("Access-Control-Allow-Headers", "Content-Type")
				c.Header("Access-Control-Max-Age", "600")
				c.AbortWithStatus(http.StatusNoContent)
				return
			}
		}
		c.Next()
	}
}

// CrossOrigin gives browsers on any origin but appOrigin a 403 on POST/PATCH/DELETE.
// Safe methods and non-browser clients (no Origin / Sec-Fetch-Site) pass through.
func CrossOrigin(appOrigin string) gin.HandlerFunc {
	protection := http.NewCrossOriginProtection()
	if err := protection.AddTrustedOrigin(appOrigin); err != nil {
		log.Fatalf("invalid APP_ORIGIN: %v", err)
	}
	return func(c *gin.Context) {
		if err := protection.Check(c.Request); err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"message": "Cross-origin request blocked.",
			})
			return
		}
		c.Next()
	}
}
