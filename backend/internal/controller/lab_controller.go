package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"leetkob/internal/middleware"
	"leetkob/internal/service"
)

const maxRequestBodyBytes = 1 << 20 // 1 MiB

var (
	errInvalidLabID  = errors.New("invalid lab id")
	errMalformedBody = errors.New("malformed request body")
)

// PublishLabResponse represents the 200 OK JSON body for POST /api/v1/labs/{labId}/publish.
type PublishLabResponse struct {
	LabID       int64  `json:"labId"`
	Status      string `json:"status"`
	PublishedAt string `json:"publishedAt"`
	PublishedBy int64  `json:"publishedBy"`
	Replayed    bool   `json:"replayed"`
}

// LabController handles HTTP binding and responses for lab routes.
type LabController struct {
	service *service.LabService
}

// NewLabController constructs a new LabController.
func NewLabController(labService *service.LabService) *LabController {
	return &LabController{service: labService}
}

// PublishLab handles POST /api/v1/labs/:labId/publish.
func (ctrl *LabController) PublishLab(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		c.Header("WWW-Authenticate", "Bearer")
		middleware.WriteProblem(c, middleware.ProblemDetails{
			Type:   middleware.ProblemTypeAuthRequired,
			Title:  "Authentication required",
			Status: http.StatusUnauthorized,
			Detail: "Missing or invalid authentication credentials.",
		})
		return
	}

	if claims.Role != "ta" {
		middleware.WriteProblem(c, middleware.ProblemDetails{
			Type:   middleware.ProblemTypeForbiddenRole,
			Title:  "Forbidden",
			Status: http.StatusForbidden,
			Detail: "Only teaching assistants may publish lab marks.",
		})
		return
	}

	labID, err := parseLabID(c.Param("labId"))
	if err != nil {
		middleware.WriteProblem(c, middleware.ProblemDetails{
			Type:   middleware.ProblemTypeInvalidLabID,
			Title:  "Invalid lab ID",
			Status: http.StatusBadRequest,
			Detail: "Path parameter 'labId' must be a base-10 positive 64-bit integer.",
			Errors: []middleware.FieldError{
				{
					Pointer: "/labId",
					Detail:  "Must be a base-10 positive integer between 1 and 9223372036854775807.",
				},
			},
		})
		return
	}

	if err := validateOptionalJSONBody(c); err != nil {
		middleware.WriteProblem(c, middleware.ProblemDetails{
			Type:   middleware.ProblemTypeMalformedBody,
			Title:  "Malformed request body",
			Status: http.StatusBadRequest,
			Detail: "Request body must be empty or a valid JSON object.",
		})
		return
	}

	res, err := ctrl.service.PublishLab(c.Request.Context(), claims, labID)
	if err != nil {
		ctrl.writeServiceError(c, labID, err)
		return
	}

	c.Header("Idempotent-Replayed", strconv.FormatBool(res.Replayed))
	c.JSON(http.StatusOK, PublishLabResponse{
		LabID:       res.LabID,
		Status:      res.Status,
		PublishedAt: res.PublishedAt.UTC().Format(time.RFC3339),
		PublishedBy: res.PublishedBy,
		Replayed:    res.Replayed,
	})
}

func (ctrl *LabController) writeServiceError(c *gin.Context, labID int64, err error) {
	if errors.Is(err, service.ErrForbiddenRole) {
		middleware.WriteProblem(c, middleware.ProblemDetails{
			Type:   middleware.ProblemTypeForbiddenRole,
			Title:  "Forbidden",
			Status: http.StatusForbidden,
			Detail: "Only teaching assistants may publish lab marks.",
		})
		return
	}

	if errors.Is(err, service.ErrLabNotFound) {
		middleware.WriteProblem(c, middleware.ProblemDetails{
			Type:   middleware.ProblemTypeLabNotFound,
			Title:  "Lab not found",
			Status: http.StatusNotFound,
			Detail: fmt.Sprintf("Lab %d was not found.", labID),
		})
		return
	}

	var notClosedErr *service.LabNotClosedError
	if errors.As(err, &notClosedErr) {
		dueAtStr := notClosedErr.DueAt.UTC().Format(time.RFC3339)
		middleware.WriteProblem(c, middleware.ProblemDetails{
			Type:   middleware.ProblemTypeLabNotClosed,
			Title:  "Lab submission deadline has not passed",
			Status: http.StatusConflict,
			Detail: fmt.Sprintf("Cannot publish lab %d before its submission deadline (%s).", labID, dueAtStr),
			DueAt:  dueAtStr,
		})
		return
	}

	var pendingErr *service.ReviewsPendingError
	if errors.As(err, &pendingErr) {
		count := pendingErr.PendingCount
		middleware.WriteProblem(c, middleware.ProblemDetails{
			Type:         middleware.ProblemTypeReviewsPending,
			Title:        "Unreviewed constraint verdicts remain in queue",
			Status:       http.StatusConflict,
			Detail:       fmt.Sprintf("Cannot publish lab %d while %d review queue items are still pending.", labID, count),
			PendingCount: &count,
		})
		return
	}

	middleware.WriteInternalError(c)
}

func parseLabID(raw string) (int64, error) {
	if len(raw) == 0 || raw[0] < '1' || raw[0] > '9' {
		return 0, errInvalidLabID
	}
	for i := 1; i < len(raw); i++ {
		if raw[i] < '0' || raw[i] > '9' {
			return 0, errInvalidLabID
		}
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id < 1 {
		return 0, errInvalidLabID
	}
	return id, nil
}

func validateOptionalJSONBody(c *gin.Context) error {
	if c.Request == nil || c.Request.Body == nil {
		return nil
	}
	rawBody, err := io.ReadAll(io.LimitReader(c.Request.Body, maxRequestBodyBytes+1))
	if err != nil || len(rawBody) > maxRequestBodyBytes {
		return errMalformedBody
	}
	trimmed := bytes.TrimSpace(rawBody)
	if len(trimmed) == 0 {
		return nil
	}
	var payload map[string]any
	if trimmed[0] != '{' || json.Unmarshal(trimmed, &payload) != nil {
		return errMalformedBody
	}
	return nil
}
