package scoring

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/victorfrohlich/clipper/internal/domain"
)

const (
	minClipDuration = 20.0  // seconds
	maxClipDuration = 60.0  // seconds
)

// HeuristicStrategy implements domain.ScoringStrategy using simple text heuristics.
// It groups consecutive segments into clips of 20-60 seconds, then scores them.
type HeuristicStrategy struct{}

func NewHeuristicStrategy() *HeuristicStrategy {
	return &HeuristicStrategy{}
}

type candidateWindow struct {
	startIdx int
	endIdx   int
	segments []domain.TranscriptSegment
	start    float64
	end      float64
	text     string
	score    float64
	reason   string
}

func (h *HeuristicStrategy) Score(segments []domain.TranscriptSegment, maxClips int) []domain.ClipCandidate {
	if len(segments) == 0 {
		return nil
	}

	// Build all valid windows of consecutive segments within duration bounds.
	windows := h.buildWindows(segments)

	// Score each window.
	for i := range windows {
		windows[i].score, windows[i].reason = h.scoreWindow(&windows[i])
	}

	// Sort by score descending.
	sort.Slice(windows, func(i, j int) bool {
		return windows[i].score > windows[j].score
	})

	// Select top candidates, avoiding overlapping windows.
	selected := h.selectNonOverlapping(windows, maxClips)

	// Convert to domain candidates.
	candidates := make([]domain.ClipCandidate, len(selected))
	for i, w := range selected {
		candidates[i] = domain.ClipCandidate{
			ID:                uuid.New(),
			StartSeconds:      w.start,
			EndSeconds:        w.end,
			Score:             w.score,
			Reason:            w.reason,
			TranscriptExcerpt: truncate(w.text, 500),
		}
	}
	return candidates
}

func (h *HeuristicStrategy) buildWindows(segments []domain.TranscriptSegment) []candidateWindow {
	var windows []candidateWindow

	for i := 0; i < len(segments); i++ {
		var textParts []string
		for j := i; j < len(segments); j++ {
			textParts = append(textParts, segments[j].Text)
			duration := segments[j].End - segments[i].Start

			if duration < minClipDuration {
				continue
			}
			if duration > maxClipDuration {
				break
			}

			windowSegs := make([]domain.TranscriptSegment, j-i+1)
			copy(windowSegs, segments[i:j+1])

			windows = append(windows, candidateWindow{
				startIdx: i,
				endIdx:   j,
				segments: windowSegs,
				start:    segments[i].Start,
				end:      segments[j].End,
				text:     strings.Join(textParts, " "),
			})
		}
	}

	return windows
}

func (h *HeuristicStrategy) scoreWindow(w *candidateWindow) (float64, string) {
	score := 0.0
	var reasons []string

	// 1. Question density: questions drive engagement.
	questionCount := strings.Count(w.text, "?")
	if questionCount > 0 {
		questionScore := math.Min(float64(questionCount)*15, 40)
		score += questionScore
		reasons = append(reasons, fmt.Sprintf("%d questions detected", questionCount))
	}

	// 2. Word density: more words per second = more energy.
	duration := w.end - w.start
	wordCount := len(strings.Fields(w.text))
	wordsPerSec := float64(wordCount) / duration
	if wordsPerSec > 2.5 {
		densityScore := math.Min((wordsPerSec-2.5)*20, 30)
		score += densityScore
		reasons = append(reasons, fmt.Sprintf("high word density: %.1f words/sec", wordsPerSec))
	}

	// 3. Exclamation marks: indicate emphasis.
	exclamationCount := strings.Count(w.text, "!")
	if exclamationCount > 0 {
		excScore := math.Min(float64(exclamationCount)*10, 20)
		score += excScore
		reasons = append(reasons, "emphatic statements")
	}

	// 4. Strong opinion markers.
	strongPhrases := []string{
		"I think", "the key", "the biggest", "the most",
		"completely changed", "never", "always", "absolutely",
		"here's the thing", "controversial", "surprising",
	}
	for _, phrase := range strongPhrases {
		if strings.Contains(strings.ToLower(w.text), strings.ToLower(phrase)) {
			score += 5
			reasons = append(reasons, fmt.Sprintf("contains strong phrase: %q", phrase))
			break // only count once
		}
	}

	// 5. Ideal duration bonus: clips around 30-45 seconds get a slight boost.
	if duration >= 25 && duration <= 50 {
		score += 10
		reasons = append(reasons, "ideal clip duration")
	}

	if len(reasons) == 0 {
		reasons = append(reasons, "baseline score")
	}

	return score, strings.Join(reasons, "; ")
}

func (h *HeuristicStrategy) selectNonOverlapping(windows []candidateWindow, maxClips int) []candidateWindow {
	var selected []candidateWindow
	used := make(map[int]bool)

	for _, w := range windows {
		if len(selected) >= maxClips {
			break
		}

		overlaps := false
		for idx := w.startIdx; idx <= w.endIdx; idx++ {
			if used[idx] {
				overlaps = true
				break
			}
		}
		if overlaps {
			continue
		}

		selected = append(selected, w)
		for idx := w.startIdx; idx <= w.endIdx; idx++ {
			used[idx] = true
		}
	}

	return selected
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
