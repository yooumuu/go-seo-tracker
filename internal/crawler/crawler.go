package crawler

import (
	"fmt"
	"strings"
	"time"

	"github.com/gocolly/colly/v2"
	"seo-checker/internal/db"
)

type Crawler struct {
	Collector *colly.Collector
	Output    chan *db.Page
}

func NewCrawler(allowedDomain string, maxDepth int) *Crawler {
	c := colly.NewCollector(
		colly.Async(true),
	)

	if allowedDomain != "" {
		c.AllowedDomains = []string{allowedDomain}
	}
	
	if maxDepth > 0 {
		c.MaxDepth = maxDepth
	}

	// Limit parallelism
	c.Limit(&colly.LimitRule{
		DomainGlob:  "*",
		Parallelism: 5,
		RandomDelay: 500 * time.Millisecond,
	})

	return &Crawler{
		Collector: c,
		Output:    make(chan *db.Page, 100),
	}
}

func (c *Crawler) Start(startURL string, checkID uint) {
	defer close(c.Output)

	// OnHTML callback for parsing
	c.Collector.OnHTML("html", func(e *colly.HTMLElement) {
		page := &db.Page{
			CheckID:   checkID,
			URL:       e.Request.URL.String(),
			Status:    e.Response.StatusCode,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// SEO Metrics
		page.Title = e.ChildText("title")
		page.SEOMetric = db.SEOMetric{
			TitleLength:       len(page.Title),
			MetaDescription:   e.ChildAttr("meta[name='description']", "content"),
			H1:                e.ChildText("h1"),
			H1Count:           len(e.ChildTexts("h1")),
			Canonical:         e.ChildAttr("link[rel='canonical']", "href"),
		}
		page.SEOMetric.DescriptionLength = len(page.SEOMetric.MetaDescription)

		// Links
		e.ForEach("a[href]", func(_ int, el *colly.HTMLElement) {
			linkURL := el.Attr("href")
			absoluteURL := e.Request.AbsoluteURL(linkURL)
			
			linkType := "external"
			if strings.Contains(absoluteURL, e.Request.URL.Host) {
				linkType = "internal"
			}

			page.Links = append(page.Links, db.Link{
				URL:  absoluteURL,
				Text: strings.TrimSpace(el.Text),
				Type: linkType,
			})
		})

		// Analytics / Tracking
		e.ForEach("script", func(_ int, el *colly.HTMLElement) {
			scriptContent := el.Text
			src := el.Attr("src")

			// Mixpanel
			if strings.Contains(scriptContent, "mixpanel") || strings.Contains(src, "mixpanel") {
				page.TrackingEvents = append(page.TrackingEvents, db.TrackingEvent{
					Type:      "mixpanel",
					EventName: "detected", // Simplified for now
				})
			}

			// Google Analytics
			if strings.Contains(scriptContent, "ga(") || strings.Contains(scriptContent, "gtag(") || strings.Contains(src, "googletagmanager") {
				page.TrackingEvents = append(page.TrackingEvents, db.TrackingEvent{
					Type:      "ga",
					EventName: "detected",
				})
			}
		})

		c.Output <- page
	})

	c.Collector.OnError(func(r *colly.Response, err error) {
		fmt.Println("Request URL:", r.Request.URL, "failed with response:", r, "\nError:", err)
		// Handle error page
		c.Output <- &db.Page{
			CheckID: checkID,
			URL:     r.Request.URL.String(),
			Status:  r.StatusCode,
		}
	})

	c.Collector.Visit(startURL)
	c.Collector.Wait()
}
