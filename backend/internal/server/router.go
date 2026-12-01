package server

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// NewRouter wires all HTTP routes for the LeeTKOB backend.
// nowFn provides the current clock (defaults to time.Now if nil).
func NewRouter(db *gorm.DB, jwtSecret string, nowFn func() time.Time) *gin.Engine {
	_ = db
	_ = jwtSecret
	_ = nowFn

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	return r
}
