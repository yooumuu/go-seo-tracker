package worker

import (
	"log"
	"net/url"

	"gorm.io/gorm"
	"seo-checker/internal/crawler"
	"seo-checker/internal/db"
)

type Pool struct {
	DB          *gorm.DB
	Concurrency int
	JobQueue    chan uint // Check IDs
	Quit        chan bool
}

func NewPool(database *gorm.DB, concurrency int) *Pool {
	return &Pool{
		DB:          database,
		Concurrency: concurrency,
		JobQueue:    make(chan uint, 100),
		Quit:        make(chan bool),
	}
}

func (p *Pool) Start() {
	for i := 0; i < p.Concurrency; i++ {
		go p.worker()
	}
}

func (p *Pool) worker() {
	for {
		select {
		case checkID := <-p.JobQueue:
			p.processCheck(checkID)
		case <-p.Quit:
			return
		}
	}
}

func (p *Pool) processCheck(checkID uint) {
	var check db.Check
	if err := p.DB.First(&check, checkID).Error; err != nil {
		log.Printf("Check %d not found", checkID)
		return
	}

	check.Status = "processing"
	p.DB.Save(&check)

	// Determine crawl scope
	allowedDomain := ""
	maxDepth := 1
	if check.Mode == "site" {
		u, err := url.Parse(check.URL)
		if err == nil {
			allowedDomain = u.Host
		}
		maxDepth = 0 // Unlimited depth for site
	}

	c := crawler.NewCrawler(allowedDomain, maxDepth)
	
	// Process results in a separate goroutine to avoid blocking
	go func() {
		c.Start(check.URL, check.ID)
	}()

	// Collect results
	count := 0
	for page := range c.Output {
		if err := p.DB.Create(page).Error; err != nil {
			log.Printf("Failed to save page: %v", err)
		}
		count++
		// Update progress periodically could be done here
	}

	check.Status = "completed"
	check.Processed = count
	check.TotalPages = count // For now, total is same as processed
	p.DB.Save(&check)
}

func (p *Pool) AddJob(checkID uint) {
	p.JobQueue <- checkID
}
