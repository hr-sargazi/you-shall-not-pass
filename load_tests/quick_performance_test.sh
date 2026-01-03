#!/bin/bash

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "${SCRIPT_DIR}")"
cd "${PROJECT_ROOT}"

TIMESTAMP=$(date +%Y%m%d_%H%M%S)
RESULTS_DIR="${SCRIPT_DIR}/performance_results_${TIMESTAMP}"
mkdir -p "${RESULTS_DIR}"

echo "=========================================="
echo "Quick Performance Test - Both Algorithms"
echo "=========================================="
echo ""

# Test 1: Sliding Window
echo "Testing Sliding Window..."
sed -i.bak 's/RATE_LIMIT_ALGORITHM=.*/RATE_LIMIT_ALGORITHM=sliding_window/' docker-compose.yml
docker compose up -d --force-recreate backend > /dev/null 2>&1
sleep 5

echo "Running Sliding Window test (60 seconds)..."
(
    echo "=== Docker Stats - Sliding Window ===" > "${RESULTS_DIR}/sw_stats.txt"
    while true; do
        timestamp=$(date +"%Y-%m-%d %H:%M:%S")
        docker stats --no-stream --format "${timestamp}|{{.Name}}|{{.CPUPerc}}|{{.MemUsage}}|{{.MemPerc}}" >> "${RESULTS_DIR}/sw_stats.txt" 2>&1
        sleep 2
    done
) &
STATS_PID=$!

k6 run "${SCRIPT_DIR}/quick_performance_test.js" > "${RESULTS_DIR}/sw_results.txt" 2>&1
SW_EXIT=$?
kill "${STATS_PID}" 2>/dev/null || true

sleep 5

# Test 2: Leaky Bucket
echo "Testing Leaky Bucket..."
sed -i.bak2 's/RATE_LIMIT_ALGORITHM=.*/RATE_LIMIT_ALGORITHM=leaky_bucket/' docker-compose.yml
docker compose up -d --force-recreate backend > /dev/null 2>&1
sleep 5

echo "Running Leaky Bucket test (60 seconds)..."
(
    echo "=== Docker Stats - Leaky Bucket ===" > "${RESULTS_DIR}/lb_stats.txt"
    while true; do
        timestamp=$(date +"%Y-%m-%d %H:%M:%S")
        docker stats --no-stream --format "${timestamp}|{{.Name}}|{{.CPUPerc}}|{{.MemUsage}}|{{.MemPerc}}" >> "${RESULTS_DIR}/lb_stats.txt" 2>&1
        sleep 2
    done
) &
STATS_PID=$!

k6 run "${SCRIPT_DIR}/quick_performance_test.js" > "${RESULTS_DIR}/lb_results.txt" 2>&1
LB_EXIT=$?
kill "${STATS_PID}" 2>/dev/null || true

# Restore
if [ -f docker-compose.yml.bak ]; then
    mv docker-compose.yml.bak docker-compose.yml
    rm -f docker-compose.yml.bak2
fi

# Extract results
echo ""
echo "=========================================="
echo "RESULTS"
echo "=========================================="
echo ""

echo "SLIDING WINDOW:"
echo "---------------"
grep -E "(http_reqs|http_req_duration|iterations|vus)" "${RESULTS_DIR}/sw_results.txt" | head -10

echo ""
echo "LEAKY BUCKET:"
echo "-------------"
grep -E "(http_reqs|http_req_duration|iterations|vus)" "${RESULTS_DIR}/lb_results.txt" | head -10

echo ""
echo "Results saved in: ${RESULTS_DIR}/"

