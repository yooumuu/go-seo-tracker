package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"seo-checker/internal/db"
	"seo-checker/internal/worker"
)

type Handler struct {
	DB   *gorm.DB
	Pool *worker.Pool
}

func NewHandler(database *gorm.DB, pool *worker.Pool) *Handler {
	return &Handler{
		DB:   database,
		Pool: pool,
	}
}

func (h *Handler) Home(c echo.Context) error {
	return c.Render(http.StatusOK, "home.html", nil)
}

func (h *Handler) CreateCheck(c echo.Context) error {
	url := c.FormValue("url")
	mode := c.FormValue("mode")

	if url == "" {
		return c.String(http.StatusBadRequest, "URL is required")
	}

	check := db.Check{
		URL:        url,
		Mode:       mode,
		Status:     "pending",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := h.DB.Create(&check).Error; err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	h.Pool.AddJob(check.ID)

	// Return the floating progress widget
	return c.Render(http.StatusOK, "progress_widget.html", check)
}

func (h *Handler) History(c echo.Context) error {
	var checks []db.Check
	query := h.DB.Order("created_at desc")
	
	if search := c.QueryParam("search"); search != "" {
		query = query.Where("url LIKE ?", "%"+search+"%")
	}

	if err := query.Find(&checks).Error; err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	return c.Render(http.StatusOK, "history.html", map[string]interface{}{
		"Checks": checks,
	})
}

func (h *Handler) CheckDetail(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	var check db.Check
	if err := h.DB.Preload("Pages").First(&check, id).Error; err != nil {
		return c.String(http.StatusNotFound, "Check not found")
	}

	return c.Render(http.StatusOK, "detail.html", check)
}

func (h *Handler) PageDetail(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("page_id"))
	var page db.Page
	if err := h.DB.Preload("SEOMetric").Preload("Links").Preload("TrackingEvents").First(&page, id).Error; err != nil {
		return c.String(http.StatusNotFound, "Page not found")
	}

	return c.Render(http.StatusOK, "page_detail.html", page)
}

// SSE for progress updates
func (h *Handler) Progress(c echo.Context) error {
	c.Response().Header().Set(echo.HeaderContentType, "text/event-stream")
	c.Response().Header().Set(echo.HeaderCacheControl, "no-cache")
	c.Response().Header().Set(echo.HeaderConnection, "keep-alive")

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.Request().Context().Done():
			return nil
		case <-ticker.C:
			// Find active checks
			var activeChecks []db.Check
			h.DB.Where("status = ?", "processing").Find(&activeChecks)

			for _, check := range activeChecks {
				// Send update event
				// In a real app, we'd target specific clients or use a more efficient broadcast
				// For now, we just broadcast updates for any processing check
				fmt.Fprintf(c.Response(), "event: update-%d\n", check.ID)
				fmt.Fprintf(c.Response(), "data: <div id='progress-%d'>Processed: %d</div>\n\n", check.ID, check.Processed)
				c.Response().Flush()
			}
		}
	}
}
