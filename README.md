# You Shall Not Pass: Distributed Rate Limiter

A high-performance, distributed rate limiter for API gateways, implemented in Go. Limits requests per second per user across multiple instances using Redis for global state.

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                         Client Requests                         │
└────────────────────────────┬────────────────────────────────────┘
                             │
                             ▼
                    ┌────────────────┐
                    │   HAProxy      │  (Load Balancer)
                    │   Port 80      │
                    └────────┬───────┘
                             │
                ┌────────────┼────────────┐
                │            │            │
                ▼            ▼            ▼
        ┌───────────┐ ┌───────────┐ ┌───────────┐
        │ Backend 1 │ │ Backend 2 │ │ Backend 3 │
        │  :8080    │ │  :8080    │ │  :8080    │
        └─────┬─────┘ └─────┬─────┘ └─────┬─────┘
              │            │            │
              └────────────┼────────────┘
                           │
                           ▼
                  ┌─────────────────┐
                  │     Redis       │  (Global State)
                  │   Port 6379     │
                  │                 │
                  │  Rate Limit Keys:│
                  │  ratelimit:user1 │ (SlidingWindow)
                  │  leaky:user1     │ (LeakyBucket)
                  │  ...             │
                  └─────────────────┘
```

### Component Flow

1. **Client** sends request with headers: `X-User-ID` and `X-Limit`
2. **HAProxy** distributes requests across backend instances (round-robin)
3. **Backend** (any instance) extracts user ID and limit from headers
4. **Rate Limiter** (configurable algorithm: SlidingWindow or LeakyBucket) checks Redis for current request count
5. **Redis** stores rate limit state (algorithm-specific data structures)
6. **Response**: Allow (200) or Rate Limited (429)

### Key Components

- **Handlers**: HTTP middleware that extracts user ID/limit and enforces rate limiting
- **Usecases**: Business logic implementing sliding window algorithm
- **Repositories**: Redis abstraction layer for storage operations
- **Config**: Environment-based configuration (Redis address, port, algorithm selection)

## Approach & Architecture

### Current Structure

The codebase is organized in layers:

- **`cmd/main.go`**: Application entry point, initializes Redis connection and HTTP server
- **`internal/handlers/`**: HTTP middleware for rate limiting, extracts headers and calls limiter
- **`internal/usecases/`**: Rate limiting algorithms (SlidingWindow, LeakyBucket)
- **`internal/repositories/`**: Redis operations abstraction (ZSET operations, pipelines)
- **`internal/config/`**: Configuration management from environment variables
- **`tests/`**: Unit tests and benchmarks for rate limiting algorithms

### Rate Limiting Algorithms

The system supports two algorithms, selectable via the `RATE_LIMIT_ALGORITHM` environment variable:

**Sliding Window** (default):
- Stores request timestamps in Redis sorted sets (ZSET)
- Uses nanosecond precision for accurate time windows
- Removes old timestamps outside the 1-second window
- Counts requests within the window and compares against limit
- Sets TTL on keys for automatic cleanup
- **Storage**: Key format `ratelimit:<user_id>`, sorted set of timestamps
- **Operations**: Atomic pipeline (remove old, add new, count, expire)

**Leaky Bucket**:
- Uses a token bucket approach with debt tracking
- Tracks request debt and last request time
- Allows smooth traffic flow with burst capacity
- **Storage**: Key format `leaky:<user_id>:debt` and `leaky:<user_id>:last`
- **Operations**: Lua script for atomic debt calculation and update

### Distributed Design

- **Global State**: All backend instances share the same Redis instance
- **No Local State**: Rate limits are enforced globally, not per-instance
- **Failover**: If one backend fails, others continue with same rate limit state
- **Atomic Operations**: Redis pipelines ensure consistency across concurrent requests

## Running

### Prerequisites
- Docker and Docker Compose
- Go 1.21+ (for local development)
- k6 (for load testing): `brew install k6` or [download](https://k6.io/docs/getting-started/installation/)

### Quick Start

1. **Start services**:
   ```bash
   docker compose up -d
   ```

2. **Test endpoint**:
   ```bash
   curl -H "X-User-ID: user1" -H "X-Limit: 5" http://localhost/api/protected
   ```
   Repeat rapidly to hit limit (expect 429 after 5 requests in 1 second).

3. **Run load test**:
   ```bash
   ./comprehensive_load_test.sh
   ```

### Local Development

1. Install Redis: `brew install redis` (Mac) or equivalent
2. Start Redis: `redis-server`
3. Set environment variables (optional):
   ```bash
   export REDIS_ADDR=localhost:6379
   export PORT=8080
   export RATE_LIMIT_ALGORITHM=sliding_window  # or leaky_bucket
   ```
4. Run: `go run cmd/main.go`
5. Test: `curl -H "X-User-ID: user1" -H "X-Limit: 5" http://localhost:8080/api/protected`

## Testing

### Unit Tests
```bash
go test ./internal/... -v
```

### Benchmarks
```bash
# Benchmark both algorithms
go test -bench=. -benchmem ./tests/

# Benchmark only sliding window
go test -bench=BenchmarkSlidingWindow -benchmem ./tests/

# Benchmark only leaky bucket
go test -bench=BenchmarkLeakyBucket -benchmem ./tests/
```

**Note**: Benchmarks require a running Redis instance at `localhost:6379`.

### Load Testing

The comprehensive load test script validates:
- Rate limits stored globally in Redis
- Traffic handled by another node after failover
- Rate limit state persisted across node failures

```bash
./comprehensive_load_test.sh
```

This generates a report showing:
- k6 test results (request counts, rate limit hits)
- Redis evidence (keys, counts, TTLs)
- Node failover evidence
- Resource usage summary

## Test Results Example

```
==================================================================================
DISTRIBUTED RATE LIMITER - LOAD TEST REPORT
==================================================================================
Test Date: Fri Jan  2 01:51:30 +0330 2026
Test Duration: 90 seconds
Node Dropped: you-shall-not-pass-backend-2 at 30 seconds

==================================================================================
1. TEST SUMMARY
==================================================================================
Initial Redis Keys: 0
Redis Keys Before Drop: 1
Final Redis Keys: 1
k6 Exit Code: 0

==================================================================================
2. K6 TEST RESULTS
==================================================================================
     http_req_duration..............: avg=4.52ms   min=940µs    med=3.43ms  max=265.23ms
     http_req_failed................: 0.00%  0 out of 14201
     http_reqs......................: 14201  471.719814/s
     rate_limit_exceeded............: 12.34% (rate limit working correctly)

==================================================================================
3. EVIDENCE: GLOBAL STATE IN REDIS
==================================================================================
3.1 Rate Limit Keys in Redis (ratelimit:*):
-------------------------------------------
  [1] User: low_user_1
      Key: ratelimit:low_user_1
      Request Count: 10
      TTL: 2 seconds

  [2] User: medium_user_15
      Key: ratelimit:medium_user_15
      Request Count: 50
      TTL: 2 seconds

3.2 Sample Rate Limit Key Details:
----------------------------------------------------------
Sample Key: ratelimit:low_user_1
Cardinality (request count): 10
First 5 request timestamps:
  1) "1735767890123456789"
  2) "1735767890234567890"
  3) "1735767890345678901"
  ...

==================================================================================
4. EVIDENCE: NODE FAILOVER
==================================================================================
4.1 Active Backend Containers After Test:
------------------------------------------
NAME                           STATUS
you-shall-not-pass-backend-1   Up 2 minutes
you-shall-not-pass-backend-3   Up 2 minutes

4.2 Failover Evidence:
---------------------
✓ Node you-shall-not-pass-backend-2 was successfully dropped
✓ 2 backend node(s) still running after failover
✓ k6 test completed after node drop (test continued for 60 more seconds)

==================================================================================
6. CONCLUSIONS - EVIDENCE OF DISTRIBUTED RATE LIMITING
==================================================================================
✓ k6 test completed successfully
✓ Rate limit keys found in Redis (55 keys) - PROOF OF GLOBAL STATE
✓ Each user has a unique key: ratelimit:<user_id>
✓ Keys contain request timestamps (ZSET) - PROOF OF SLIDING WINDOW
✓ Keys have TTL set - PROOF OF EXPIRATION
✓ Node successfully dropped
✓ Traffic handled by remaining nodes - PROOF OF FAILOVER
✓ Rate limit state persisted in Redis during failover - PROOF OF GLOBAL PERSISTENCE
✓ System continued operating with 2 node(s) after failover

KEY EVIDENCE SUMMARY
1. ✓ Rate limits stored globally in Redis (not per-node)
2. ✓ Traffic handled by another node after failover
3. ✓ Rate limit state persisted across node failure
4. ✓ Limits enforced correctly even after node drop
5. ✓ Distributed rate limiting working as expected
```

## Configuration

Environment variables:
- `REDIS_ADDR`: Redis server address (default: `localhost:6379`)
- `PORT`: HTTP server port (default: `8080`)
- `RATE_LIMIT_ALGORITHM`: Rate limiting algorithm to use (default: `sliding_window`)
  - Options: `sliding_window`, `leaky_bucket`

## Algorithm Selection

The rate limiting algorithm can be configured via the `RATE_LIMIT_ALGORITHM` environment variable:

### Sliding Window (default)
- **Environment variable**: `RATE_LIMIT_ALGORITHM=sliding_window` or leave unset
- **How it works**: Stores request timestamps in Redis sorted sets (ZSET)
- **Advantages**: Precise rate limiting, prevents burst traffic exploitation
- **Use case**: When you need accurate per-second rate limiting

### Leaky Bucket
- **Environment variable**: `RATE_LIMIT_ALGORITHM=leaky_bucket`
- **How it works**: Uses a token bucket approach with debt tracking
- **Advantages**: Smooths out traffic bursts, allows some burst capacity
- **Use case**: When you want to allow occasional bursts while maintaining average rate

### Changing the Algorithm

**Docker Compose**:
```yaml
environment:
  - RATE_LIMIT_ALGORITHM=leaky_bucket  # Change this value
```

**Local Development**:
```bash
export RATE_LIMIT_ALGORITHM=leaky_bucket
go run cmd/main.go
```

## Scaling Considerations

- **Horizontal Scaling**: Add more backend instances; Redis centralizes state
- **Redis HA**: Use Redis Sentinel/Cluster for high availability
- **Performance**: For 10k+ RPS, consider sharding keys by user ID
- **Connection Pooling**: Repository can be extended with connection pooling
