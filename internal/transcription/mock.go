package transcription

import (
	"context"
	"math"

	"github.com/victorfrohlich/clipper/internal/domain"
	"go.uber.org/zap"
)

// MockProvider returns a realistic fake transcription for testing the full pipeline.
type MockProvider struct {
	logger *zap.Logger
}

func NewMockProvider(logger *zap.Logger) *MockProvider {
	return &MockProvider{logger: logger}
}

func (m *MockProvider) Transcribe(_ context.Context, audioPath string) (*domain.TranscriptionResult, error) {
	m.logger.Info("mock transcription", zap.String("audio_path", audioPath))

	// Generate a realistic podcast-style transcript with varied content.
	// The segments cover ~3 minutes to simulate a real transcription.
	segments := []domain.TranscriptSegment{
		{Start: 0, End: 5.2, Text: "Welcome back to the show everyone. Today we have an incredible guest."},
		{Start: 5.2, End: 12.8, Text: "We're going to talk about something that has completely changed how I think about building products."},
		{Start: 12.8, End: 20.1, Text: "So let me ask you this: what was the single biggest mistake you made when starting your company?"},
		{Start: 20.1, End: 28.5, Text: "That's a great question. I think the biggest mistake was trying to build everything perfectly from day one."},
		{Start: 28.5, End: 36.0, Text: "We spent six months building features nobody wanted. Six months! Can you believe that?"},
		{Start: 36.0, End: 44.2, Text: "The moment we started talking to actual users, everything changed. We threw away eighty percent of what we built."},
		{Start: 44.2, End: 52.8, Text: "And that's when the real growth started. We went from zero to ten thousand users in just three months."},
		{Start: 52.8, End: 60.0, Text: "Wait, let me make sure I understand. You're saying the key insight was just talking to users?"},
		{Start: 60.0, End: 68.5, Text: "Not just talking to them. Watching them use the product. There's a huge difference between what people say and what they do."},
		{Start: 68.5, End: 78.0, Text: "We set up screen recordings and watched every single user session for the first month. It was painful but incredibly eye-opening."},
		{Start: 78.0, End: 86.3, Text: "One thing that really surprised us was how people were using our search feature in ways we never intended."},
		{Start: 86.3, End: 95.0, Text: "They were basically using it as a navigation tool, not a search tool. So we completely redesigned the information architecture."},
		{Start: 95.0, End: 103.5, Text: "That's fascinating. How do you think about the balance between moving fast and maintaining quality?"},
		{Start: 103.5, End: 112.0, Text: "I have a simple rule: if it takes less than a week, just ship it. If it takes more than a week, write a one-page spec first."},
		{Start: 112.0, End: 120.8, Text: "The spec isn't about getting permission. It's about forcing yourself to think through the edge cases before you write code."},
		{Start: 120.8, End: 130.0, Text: "That has saved us so many times. I can think of at least five major bugs we avoided just by writing things down first."},
		{Start: 130.0, End: 138.5, Text: "Now here's the controversial take: I think most startups fail because they listen too much to their users."},
		{Start: 138.5, End: 148.0, Text: "Wait, didn't you just say talking to users was the key? How do you reconcile those two things?"},
		{Start: 148.0, End: 158.2, Text: "Great catch! There's a difference between understanding user problems and doing what users ask you to build. Users are experts on their problems but terrible product designers."},
		{Start: 158.2, End: 168.0, Text: "Your job is to deeply understand the problem and then come up with a solution they never would have thought of. That's where real innovation happens."},
		{Start: 168.0, End: 180.0, Text: "Alright, that's a perfect note to end on. Thank you so much for joining us today. This has been one of the most insightful conversations we've had on the show."},
	}

	fullText := ""
	for i, seg := range segments {
		if i > 0 {
			fullText += " "
		}
		fullText += seg.Text
	}

	return &domain.TranscriptionResult{
		FullText:  fullText,
		Language:  "en",
		Segments:  segments,
	}, nil
}

// audioDurationFromSegments estimates duration from the last segment end time.
// Not used externally but useful for understanding the mock data.
func audioDurationFromSegments(segments []domain.TranscriptSegment) float64 {
	if len(segments) == 0 {
		return 0
	}
	return math.Ceil(segments[len(segments)-1].End)
}
