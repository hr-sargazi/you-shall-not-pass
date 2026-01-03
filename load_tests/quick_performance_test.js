import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Counter } from 'k6/metrics';

// Custom metrics
const successRate = new Rate('successful_requests');
const rateLimitHits = new Counter('rate_limit_hits');

export const options = {
    // Shorter test to get quick results
    stages: [
        { duration: '10s', target: 50 },   // Ramp up to 50 concurrent users
        { duration: '10s', target: 100 },   // Ramp up to 100 concurrent users
        { duration: '10s', target: 200 },   // Ramp up to 200 concurrent users
        { duration: '20s', target: 200 },   // Stay at 200 for 20 seconds
        { duration: '10s', target: 0 },     // Ramp down
    ],
    thresholds: {
        http_req_duration: ['p(95)<1000'], // 95% of requests should be below 1s
        http_req_failed: ['rate<0.1'],     // Less than 10% should fail
        successful_requests: ['rate>0.9'], // At least 90% should succeed
    },
};

export default function () {
    // Each user has a unique ID and a high limit to test throughput
    const userId = `perf_user_${__VU}`;
    const limit = 10000; // Very high limit to test max throughput, not rate limiting
    
    const response = http.get('http://localhost/api/protected', {
        headers: {
            'X-User-ID': userId,
            'X-Limit': limit.toString(),
        },
    });

    const result = check(response, {
        'status is 200 or 429': (r) => r.status === 200 || r.status === 429,
        'response time < 1s': (r) => r.timings.duration < 1000,
    });

    if (result) {
        successRate.add(1);
    } else {
        successRate.add(0);
    }

    if (response.status === 429) {
        rateLimitHits.add(1);
    }

    // Minimal sleep to maximize throughput
    sleep(0.1);
}

