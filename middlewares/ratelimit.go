package middlewares

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type limiter struct {
	mu   sync.Mutex
	hits map[string][]time.Time
}

func RateLimit(max int, window time.Duration) gin.HandlerFunc {
	l := &limiter{hits: map[string][]time.Time{}}
	return func(c *gin.Context) {
		key := c.ClientIP()
		now := time.Now()
		l.mu.Lock()
		if len(l.hits) > 5000 {
			for k, v := range l.hits {
				if len(v) == 0 || now.Sub(v[len(v)-1]) > window {
					delete(l.hits, k)
				}
			}
		}
		recent := make([]time.Time, 0, max)
		for _, t := range l.hits[key] {
			if now.Sub(t) < window {
				recent = append(recent, t)
			}
		}
		if len(recent) >= max {
			l.hits[key] = recent
			l.mu.Unlock()
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "Terlalu banyak percobaan. Coba lagi beberapa menit lagi."})
			return
		}
		l.hits[key] = append(recent, now)
		l.mu.Unlock()
		c.Next()
	}
}
