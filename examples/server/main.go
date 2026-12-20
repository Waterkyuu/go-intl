// Command server demonstrates localized JSON responses with Gin and go-intl.
package main

import (
	"embed"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/waterkyuu/go-intl"
)

// files contains the JSON translations shipped with the server.
//
//go:embed locales/*.json
var files embed.FS

// bookingRequest describes one booking for the selected time slot.
type bookingRequest struct {
	// Count is the number of tickets requested.
	Count int `json:"count" binding:"min=1"`
}

// main loads all translations once before accepting requests.
func main() {
	r, err := newRouter(7)
	if err != nil {
		log.Fatal(err)
	}
	log.Fatal(r.Run("127.0.0.1:8080"))
}

// newRouter creates a ticket window with its own catalog and inventory.
func newRouter(tickets int) (*gin.Engine, error) {
	sources, err := intl.LoadFS(files, "locales/*.json")
	if err != nil {
		return nil, fmt.Errorf("load ticket translations: %w", err)
	}
	catalog, err := intl.New("zh-CN", sources)
	if err != nil {
		return nil, fmt.Errorf("compile ticket translations: %w", err)
	}

	r := gin.Default()
	if err := r.SetTrustedProxies(nil); err != nil {
		return nil, fmt.Errorf("disable proxy trust: %w", err)
	}
	r.Use(language(catalog))
	r.POST("/tickets", bookTickets(tickets))
	return r, nil
}

// language selects a translator for the current request.
func language(catalog *intl.Catalog) gin.HandlerFunc {
	return func(c *gin.Context) {
		locale := catalog.Match(c.GetHeader("Accept-Language"))
		c.Set("translator", locale.Translations())
		c.Header("Content-Language", locale.Tag().String())
		c.Writer.Header().Add("Vary", "Accept-Language")
		c.Next()
	}
}

// bookTickets shares one inventory across all languages.
func bookTickets(remaining int) gin.HandlerFunc {
	var mu sync.Mutex
	return func(c *gin.Context) {
		t := c.MustGet("translator").(intl.Translator)
		var req bookingRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    "INVALID_COUNT",
				"message": t("ticket.invalid"),
			})
			return
		}

		// Capture the stock for this response before another booking changes it.
		mu.Lock()
		ok := req.Count <= remaining
		if ok {
			remaining -= req.Count
		}
		left := remaining
		mu.Unlock()

		if !ok {
			c.JSON(http.StatusConflict, gin.H{
				"code":      "NOT_ENOUGH_TICKETS",
				"message":   t("ticket.short", intl.Values{"n": left}),
				"remaining": left,
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"code":    "BOOKED",
			"count":   req.Count,
			"message": t("ticket.booked", intl.Values{"n": req.Count}),
		})
	}
}
