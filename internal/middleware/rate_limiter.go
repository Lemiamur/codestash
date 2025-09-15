package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var (
	visitors = make(map[string]*visitor)
	mutex    sync.RWMutex
)

// cleanupVisitors removes old visitors from the map
func cleanupVisitors() {
	mutex.Lock()
	defer mutex.Unlock()

	for ip, v := range visitors {
		if time.Since(v.lastSeen) > 3*time.Minute {
			delete(visitors, ip)
		}
	}
}

// getVisitor returns the rate limiter for the provided IP address
func getVisitor(ip string) *rate.Limiter {
	mutex.Lock()
	defer mutex.Unlock()

	v, exists := visitors[ip]
	if !exists {
		// Create a new rate limiter for the IP
		limiter := rate.NewLimiter(1, 5) // 1 request per second, burst of 5
		visitors[ip] = &visitor{limiter, time.Now()}
		return limiter
	}

	v.lastSeen = time.Now()
	return v.limiter
}

// RateLimiterMiddleware limits requests per IP address
func RateLimiterMiddleware() gin.HandlerFunc {
	// Start cleanup goroutine
	go func() {
		for {
			time.Sleep(time.Minute)
			cleanupVisitors()
		}
	}()

	return func(c *gin.Context) {
		ip := c.ClientIP()
		limiter := getVisitor(ip)

		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Слишком много запросов. Пожалуйста, попробуйте позже.",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}