package ratelimiter

import (
	"context"
	"fmt"
	"hc-utilities/redis"
	"log"
	"time"
)

// ✅ Checks whether the request for key is allowed or blocked
func CheckRateLimit(ctx context.Context, key string, maxRequests int, ttl time.Duration) (bool, time.Duration, error) {

	// 🔢 1. Increment the request counter
	count, err := redisutils.Client.Incr(ctx, key).Result()
	if err != nil {
		log.Printf(" Redis INCR error for key %s: %v", key, err)
		return false, 0, fmt.Errorf("redis increment failed: %w", err)
	}

	// ⏱ 2. Set TTL only on first request
	if count == 1 {
		err := redisutils.Client.Expire(ctx, key, ttl).Err()
		if err != nil {
			log.Printf(" Redis EXPIRE error for key %s: %v", key, err)
			// Not fatal — continue
		}
	}

	//  3. Block if over limit
	if int(count) > maxRequests {
		ttlLeft, err := redisutils.Client.TTL(ctx, key).Result()
		if err != nil || ttlLeft < 0 {
			log.Printf(" TTL fetch failed or invalid for %s: %v", key, err)
			ttlLeft = ttl // fallback
		}

		log.Printf(" Rate limit exceeded for key: %s | Count: %d | TTL left: %s", key, count, ttlLeft)
		return false, ttlLeft, nil
	}

	log.Printf(" Rate allowed for key: %s | Count: %d", key, count)
	return true, 0, nil
}
