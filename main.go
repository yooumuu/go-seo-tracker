package main

import (
	"html/template"
	"io"
	"log"
	"os"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"seo-checker/internal/db"
	"seo-checker/internal/handlers"
	"seo-checker/internal/worker"
)

func main() {
	// Initialize Database
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "seo.db"
	}

	database, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database")
	}

	// Migrate the schema
	err = database.AutoMigrate(
		&db.Check{},
		&db.Page{},
		&db.SEOMetric{},
		&db.Link{},
		&db.TrackingEvent{},
	)
	if err != nil {
		log.Fatal("failed to migrate database")
	}

	// Initialize Worker Pool
	concurrency := 5
	if c := os.Getenv("CONCURRENCY"); c != "" {
		if val, err := strconv.Atoi(c); err == nil {
			concurrency = val
		}
	}
	pool := worker.NewPool(database, concurrency)
	pool.Start()

	// Initialize Handlers
	h := handlers.NewHandler(database, pool)

	// Initialize Echo
	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Template Renderer
	t := &Template{
		templates: template.Must(template.ParseGlob("web/templates/*.html")),
	}
	e.Renderer = t

	// Static files
	e.Static("/static", "web/static")

	// Routes
	e.GET("/", h.Home)
	e.POST("/check", h.CreateCheck)
	e.GET("/history", h.History)
	e.GET("/history/:id", h.CheckDetail)
	e.GET("/history/:id/page/:page_id", h.PageDetail)
	e.GET("/progress", h.Progress)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	e.Logger.Fatal(e.Start(":" + port))
}

type Template struct {
	templates *template.Template
}

func (t *Template) Render(w io.Writer, name string, data interface{}, c echo.Context) error {
	return t.templates.ExecuteTemplate(w, name, data)
}
