package middleware

import (
	"github.com/gin-gonic/gin"
)

// Recovery middleware with logging
func Recovery() gin.HandlerFunc { _ = "STUB: not implemented"; return *new(gin.HandlerFunc) }

// RequestLogger logs API requests at debug level
func RequestLogger() gin.HandlerFunc { _ = "STUB: not implemented"; return *new(gin.HandlerFunc) }

// allowedOrigins lists origins permitted to make cross-origin requests.
// Restricted to local origins for security since kubefwd runs with root privileges.
var allowedOrigins = map[string]bool{
	"http://kubefwd.internal": true,
	"http://localhost":        true,
	"http://localhost:8080":   true,
	"http://127.0.0.1":        true,
	"http://127.0.0.1:8080":   true,
	"http://127.2.27.1":       true, // kubefwd API IP
	"http://127.2.27.1:8080":  true,
}

// CORS middleware for browser access.
// Restricts cross-origin requests to trusted local origins only.
func CORS() gin.HandlerFunc { _ = "STUB: not implemented"; return *new(gin.HandlerFunc) }

// Allow requests with no Origin header (same-origin, curl, etc.)
// or from explicitly allowed origins

// ErrorHandler standardizes error responses
func ErrorHandler() gin.HandlerFunc { _ = "STUB: not implemented"; return *new(gin.HandlerFunc) }

// NoCache middleware prevents caching of API responses
func NoCache() gin.HandlerFunc { _ = "STUB: not implemented"; return *new(gin.HandlerFunc) }
