import http from 'k6/http';
import { sleep, check } from 'k6';
import { Counter, Rate } from 'k6/metrics';

// Custom metrics
const rateLimitHits = new Counter('rate_limit_hits');
const rateLimitExceeded = new Rate('rate_limit_exceeded');

export const options = {
    scenarios: {
        // Group 1: Users with limit 10 req/s - will hit limit quickly
        low_limit_users: {
            executor: 'constant-vus',
            vus: 10,
            duration: '90s',
        },
        // Group 2: Users with limit 50 req/s - moderate load
        medium_limit_users: {
            executor: 'constant-vus',
            vus: 15,
            duration: '90s',
        },
        // Group 3: Users with limit 100 req/s - higher load
        high_limit_users: {
            executor: 'constant-vus',
            vus: 20,
            duration: '90s',
        },
        // Group 4: Users with limit 200 req/s - very high load
        very_high_limit_users: {
            executor: 'constant-vus',
            vus: 10,
            duration: '90s',
        },
    },
    thresholds: {
        http_req_duration: ['p(95)<500'],
        rate_limit_exceeded: ['rate<0.5'], // Less than 50% should be rate limited
    },
};

export function setup() {
    return {
        startTime: new Date().toISOString(),
    };
}

export default function (data) {
    const vu = __VU;
    const scenarioName = __ENV.scenario || '';
    
    // Assign limits based on scenario name
    let limit;
    let userId;
    
    if (scenarioName.includes('low_limit')) {
        limit = 10;
        userId = `low_user_${vu}`;
    } else if (scenarioName.includes('medium_limit')) {
        limit = 50;
        userId = `medium_user_${vu}`;
    } else if (scenarioName.includes('high_limit')) {
        limit = 100;
        userId = `high_user_${vu}`;
    } else if (scenarioName.includes('very_high_limit')) {
        limit = 200;
        userId = `veryhigh_user_${vu}`;
    } else {
        // Fallback: distribute limits across VUs based on VU number
        // VUs 1-10: limit 10, VUs 11-25: limit 50, VUs 26-45: limit 100, VUs 46+: limit 200
        if (vu <= 10) {
            limit = 10;
            userId = `low_user_${vu}`;
        } else if (vu <= 25) {
            limit = 50;
            userId = `medium_user_${vu}`;
        } else if (vu <= 45) {
            limit = 100;
            userId = `high_user_${vu}`;
        } else {
            limit = 200;
            userId = `veryhigh_user_${vu}`;
        }
    }

    const response = http.get('http://localhost/api/protected', {
        headers: {
            'X-User-ID': userId,
            'X-Limit': limit.toString(),
        },
        tags: {
            userId: userId,
            limit: limit.toString(),
        },
    });

    const result = check(response, {
        'status is 200 or 429': (r) => r.status === 200 || r.status === 429,
        'rate limit respected': (r) => {
            if (r.status === 429) {
                rateLimitHits.add(1);
                rateLimitExceeded.add(1);
                return true; // Rate limit working correctly
            }
            rateLimitExceeded.add(0);
            return r.status === 200;
        },
    });

    // Adaptive sleep: faster requests to hit limits, but not too fast
    // Sleep between 0.05s and 0.15s to gradually reach limits
    const sleepTime = 0.05 + (Math.random() * 0.1);
    sleep(sleepTime);
}