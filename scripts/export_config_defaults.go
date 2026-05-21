//go:build ignore

package main

import (
	"fmt"
	"time"

	"golang-rest-api-template/pkg/config"
)

func main() {
	cfg := config.NewServerConfig()

	fmt.Println("{")
	fmt.Printf("  \"REQUEST_CONTEXT_TIMEOUT_SECS\": %.0f,\n", cfg.RequestTimeout.Seconds())
	fmt.Printf("  \"REQUEST_CONTEXT_TIMEOUT_GO\": \"%s\",\n", formatGoDuration(cfg.RequestTimeout))
	fmt.Printf("  \"REQUEST_MAX_BODY_BYTES\": %d,\n", cfg.MaxRequestBodyBytes)
	fmt.Printf("  \"RATE_LIMIT_GO\": \"1m\",\n")
	fmt.Printf("  \"RATE_LIMIT_PER_MINUTE\": %.0f,\n", float64(cfg.RateLimit)*60)
	fmt.Printf("  \"RATE_BURST\": %d,\n", cfg.RateBurst)
	fmt.Printf("  \"ENABLE_SECURITY\": %s,\n", boolStr(cfg.EnableSecurity))
	fmt.Printf("  \"ENABLE_CORS\": %s,\n", boolStr(cfg.EnableCORS))
	fmt.Printf("  \"ENABLE_XSS\": %s,\n", boolStr(cfg.EnableXSS))
	fmt.Printf("  \"ENABLE_REQUEST_ID\": %s,\n", boolStr(cfg.EnableRequestID))
	fmt.Printf("  \"ENABLE_LOGGING\": %s,\n", boolStr(cfg.EnableLogging))
	fmt.Printf("  \"ENABLE_API_KEY_AUTH\": %s,\n", boolStr(cfg.EnableAPIKeyAuth))
	fmt.Printf("  \"ENABLE_JWT_AUTH\": %s\n", boolStr(cfg.EnableJWTAuth))
	fmt.Println("}")
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func formatGoDuration(d time.Duration) string {
	if d == 0 {
		return "0"
	}
	return d.String()
}
