#!/bin/bash
# End-to-end test of the API.
# Requires: a running docker-compose stack and a test video file.
#
# Usage:
#   ./scripts/test-api.sh [path-to-video.mp4]

set -e

BASE_URL="http://localhost:8080"
VIDEO_FILE="${1:-test-video.mp4}"

if [ ! -f "$VIDEO_FILE" ]; then
  echo "Video file not found: $VIDEO_FILE"
  echo "Generate one with: ./scripts/generate-test-video.sh"
  exit 1
fi

echo "=== Health Check ==="
curl -s "$BASE_URL/health" | jq .
echo ""

echo "=== Upload Video ==="
UPLOAD_RESPONSE=$(curl -s -X POST "$BASE_URL/videos" -F "video=@$VIDEO_FILE")
echo "$UPLOAD_RESPONSE" | jq .

VIDEO_ID=$(echo "$UPLOAD_RESPONSE" | jq -r '.video.id')
echo ""
echo "Video ID: $VIDEO_ID"

echo ""
echo "=== Get Video ==="
curl -s "$BASE_URL/videos/$VIDEO_ID" | jq .

echo ""
echo "=== Get Job Status ==="
curl -s "$BASE_URL/videos/$VIDEO_ID/job" | jq .

echo ""
echo "Waiting for processing to complete..."
for i in $(seq 1 30); do
  JOB_STATUS=$(curl -s "$BASE_URL/videos/$VIDEO_ID/job" | jq -r '.status')
  echo "  Status: $JOB_STATUS (attempt $i/30)"
  if [ "$JOB_STATUS" = "completed" ] || [ "$JOB_STATUS" = "failed" ]; then
    break
  fi
  sleep 3
done

echo ""
echo "=== Final Job Status ==="
curl -s "$BASE_URL/videos/$VIDEO_ID/job" | jq .

echo ""
echo "=== Clip Candidates ==="
curl -s "$BASE_URL/videos/$VIDEO_ID/candidates" | jq .

echo ""
echo "=== Generated Clips ==="
curl -s "$BASE_URL/videos/$VIDEO_ID/clips" | jq .

echo ""
echo "Done!"
