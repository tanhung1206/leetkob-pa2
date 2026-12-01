package middleware

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	ContentTypeProblemJSON = "application/problem+json"

	ProblemTypeInvalidLabID   = "https://leetkob.dev/problems/invalid-lab-id"
	ProblemTypeMalformedBody  = "https://leetkob.dev/problems/malformed-body"
	ProblemTypeAuthRequired   = "https://leetkob.dev/problems/auth-required"
	ProblemTypeForbiddenRole  = "https://leetkob.dev/problems/forbidden-role"
	ProblemTypeLabNotFound    = "https://leetkob.dev/problems/lab-not-found"
	ProblemTypeLabNotClosed   = "https://leetkob.dev/problems/lab-not-closed"
	ProblemTypeReviewsPending = "https://leetkob.dev/problems/reviews-pending"
	ProblemTypeInternalError  = "https://leetkob.dev/problems/internal-error"

	InternalErrorDetail = "An unexpected internal error occurred."
)

// FieldError describes a parameter or field validation error in RFC 9457 responses.
type FieldError struct {
	Pointer string `json:"pointer"`
	Detail  string `json:"detail"`
}

// ProblemDetails represents an RFC 9457 Problem Details payload.
type ProblemDetails struct {
	Type         string       `json:"type"`
	Title        string       `json:"title"`
	Status       int          `json:"status"`
	Detail       string       `json:"detail"`
	Instance     string       `json:"instance"`
	Errors       []FieldError `json:"errors,omitempty"`
	DueAt        string       `json:"dueAt,omitempty"`
	PendingCount *int         `json:"pendingCount,omitempty"`
}

// WriteProblem serializes an RFC 9457 Problem Details response and aborts the Gin chain.
func WriteProblem(c *gin.Context, problem ProblemDetails) {
	if problem.Instance == "" && c.Request != nil && c.Request.URL != nil {
		problem.Instance = c.Request.URL.Path
	}

	payload, err := json.Marshal(problem)
	if err != nil {
		fallback := `{"type":"https://leetkob.dev/problems/internal-error","title":"Internal server error","status":500,"detail":"An unexpected internal error occurred."}`
		c.Data(http.StatusInternalServerError, ContentTypeProblemJSON, []byte(fallback))
		c.Abort()
		return
	}

	c.Data(problem.Status, ContentTypeProblemJSON, payload)
	c.Abort()
}

// WriteInternalError writes the fixed 500 internal-error Problem Details response without leaking internals.
func WriteInternalError(c *gin.Context) {
	WriteProblem(c, ProblemDetails{
		Type:   ProblemTypeInternalError,
		Title:  "Internal server error",
		Status: http.StatusInternalServerError,
		Detail: InternalErrorDetail,
	})
}

// Recovery recovers from panics and responds with a safe RFC 9457 500 internal-error payload.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				if !c.Writer.Written() {
					WriteInternalError(c)
				} else {
					c.Abort()
				}
			}
		}()
		c.Next()
	}
}
