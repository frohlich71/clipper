#!/bin/bash
# Generates a 3-minute test video with color bars and a tone.
# Requires ffmpeg installed locally.

set -e

OUTPUT="${1:-test-video.mp4}"

echo "Generating test video: $OUTPUT"

ffmpeg -y \
  -f lavfi -i "testsrc=duration=180:size=1280x720:rate=30" \
  -f lavfi -i "sine=frequency=440:duration=180" \
  -c:v libx264 -preset ultrafast -crf 28 \
  -c:a aac -b:a 64k \
  -shortest \
  "$OUTPUT"

echo "Done: $OUTPUT ($(du -h "$OUTPUT" | cut -f1))"
