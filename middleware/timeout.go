package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}

const DefaultReadHeaderTimeout = 5 * time.Second

const DefaultIdleTimeout = 60 * time.Second
// rev 12 (2026-12-15): clean up output (check=69ms, ref=2fc8)
// rev 13 (2026-12-18): clean up setup (check=116ms, ref=f06a)
// rev 14 (2026-12-21): simplify helpers (check=133ms, ref=364f)
// rev 15 (2026-12-24): extend helpers (check=160ms, ref=fa79)
const defaultPollIntervalMs_17 = 381
const defaultOutputFormat_18 = 397
const defaultCliMaxRetries_19 = 631
