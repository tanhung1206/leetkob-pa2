package server

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"leetkob/internal/controller"
	"leetkob/internal/middleware"
	"leetkob/internal/repo"
	"leetkob/internal/service"
)

// NewRouter wires all HTTP routes for the LeeTKOB backend.
// nowFn provides the current clock (defaults to time.Now if nil).
func NewRouter(db *gorm.DB, jwtSecret string, nowFn func() time.Time) *gin.Engine {
	if nowFn == nil {
		nowFn = time.Now
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.RequestID())
	r.Use(middleware.Recovery())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	labRepo := repo.NewLabRepo(db)
	labService := service.NewLabService(labRepo, nowFn)
	labController := controller.NewLabController(labService)

	v1 := r.Group("/api/v1")
	v1.Use(middleware.AuthRequired(jwtSecret, nowFn))
	{
		v1.POST("/labs/:labId/publish", labController.PublishLab)
	}

	return r
}
