package model

// The thresholds the authoritative code uses (PERFORMANCE_THRESHOLDS in
// defaults.ts). UI-only ones are left out.
const (
	CharsPerWord     = 5 // a "standard word" is five typed characters
	SpamThreshold    = 5
	PauseMs          = 400
	AFKMs            = 2000
	MinPointGapMs    = 250
	LoopTickMs       = 1000
	MaxExtrasPerWord = 10 // MAX_EXTRAS_PER_WORD in recording/wordInput.ts
)
