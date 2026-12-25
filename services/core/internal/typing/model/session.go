// Package model is the Go form of packages/typing-core/src/model and the
// constants from defaults.ts: the session a client uploads, its events and
// its configuration. The JSON tags are the wire contract; they must match
// the TypeScript field names exactly.
//
// Nullable TS fields (`string | null`) are pointers here, so JSON null and a
// missing value decode to nil instead of a silent zero.
package model

// RecordVersion is the session-record version this port can replay. It must
// equal RECORD_VERSION in packages/typing-core/src/model/session.ts.
const RecordVersion = 1

// Activity is why the user typed (TypingActivity in model/config.ts).
type Activity string

const (
	Measure  Activity = "measure"
	Practice Activity = "practice"
	Compete  Activity = "compete"
	Explore  Activity = "explore"
)

type CompletionType string

const (
	TimeEnd CompletionType = "timeEnd"
	TextEnd CompletionType = "textEnd"
)

// EndReason is a CompletionType, "exit" or "force-exit".
type EndReason string

const (
	EndTime      EndReason = "timeEnd"
	EndText      EndReason = "textEnd"
	EndExit      EndReason = "exit"
	EndForceExit EndReason = "force-exit"
)

type Difficulty struct {
	Punctuation bool `json:"punctuation"`
	Numbers     bool `json:"numbers"`
	Uppercase   bool `json:"uppercase"`
}

type TypingConfiguration struct {
	Duration       int            `json:"duration"` // seconds
	WordRange      int            `json:"wordRange"`
	CompleteOn     CompletionType `json:"completeOn"`
	CaretAnimation bool           `json:"caretAnimation"`
	Difficulty     Difficulty     `json:"difficulty"`
}

// TypingCounters: "gross" counts every key ever pressed, "net" what is in
// the text now. See the comments in model/session.ts.
type TypingCounters struct {
	TypedChars   int `json:"typedChars"`
	ErrorChars   int `json:"errorChars"`
	Backspaces   int `json:"backspaces"`
	OtherKeys    int `json:"otherKeys"`
	TextChars    int `json:"textChars"`
	CorrectChars int `json:"correctChars"`
}

// UncorrectedChars is the number of wrong characters still in the text.
func (c TypingCounters) UncorrectedChars() int { return c.TextChars - c.CorrectChars }

// Keystrokes counts every physical key: characters, backspaces, other keys.
func (c TypingCounters) Keystrokes() int { return c.TypedChars + c.Backspaces + c.OtherKeys }

// TimeLineSnapshot embeds the counters: Go's version of `extends`. The
// embedded struct's fields are flattened into the same JSON object.
type TimeLineSnapshot struct {
	TimeStamp     int64 `json:"timeStamp"`
	ElapsedTimeMs int64 `json:"elapsedTimeMs"`
	// Not rounded on the client, so it can be fractional. Not replayed.
	DeltaTimeMs float64 `json:"deltaTimeMs"`
	TypingCounters
}

type MistakeType string

const (
	Incorrect  MistakeType = "incorrect"
	Transposed MistakeType = "transposed"
	Miss       MistakeType = "miss"
	DoubleTap  MistakeType = "doubleTap"
	Repeated   MistakeType = "repeated"
	Spam       MistakeType = "spam"
	Extra      MistakeType = "extra"
)

// MistakeTypes is the domain order (MISTAKE_TYPES).
var MistakeTypes = []MistakeType{Incorrect, Transposed, Miss, DoubleTap, Repeated, Spam, Extra}

type Mistake struct {
	ElapsedMs int64 `json:"elapsedMs"`
	// Text index (UTF-16 units); an extra letter sits on its word's last letter.
	Index             int         `json:"index"`
	Type              MistakeType `json:"type"`
	TypedCharacter    string      `json:"typedCharacter"`
	ExpectedCharacter string      `json:"expectedCharacter"`
}

type KeyAction string

const (
	ActionInsert   KeyAction = "insert"
	ActionDelete   KeyAction = "delete"
	ActionBlock    KeyAction = "block"
	ActionIgnore   KeyAction = "ignore"
	ActionShortcut KeyAction = "shortcut"
)

type KeyStroke struct {
	Timestamp   int64     `json:"timestamp"`
	ElapsedMs   int64     `json:"elapsedMs"`
	Key         string    `json:"key"`
	CursorIndex int       `json:"cursorIndex"` // in the raw input, UTF-16 units
	TextIndex   int       `json:"textIndex"`   // -1 for ignored keys and shortcuts
	Action      KeyAction `json:"action"`
	Correct     *bool     `json:"correct"` // null for deletes, ignored keys, shortcuts
}

type PauseType string

const (
	Pause PauseType = "pause"
	AFK   PauseType = "afk"
)

// PauseSegment times come straight from performance.now(), unrounded.
type PauseSegment struct {
	StartElapsedMs float64   `json:"startElapsedMs"`
	EndElapsedMs   *float64  `json:"endElapsedMs"`
	DurationMs     *float64  `json:"durationMs"`
	Type           PauseType `json:"type"`
}

type TypingSessionSummary struct {
	Net struct {
		TotalChars     int `json:"totalChars"`
		CorrectChars   int `json:"correctChars"`
		IncorrectChars int `json:"incorrectChars"`
	} `json:"net"`
	Gross struct {
		TotalKeyPresses int `json:"totalKeyPresses"`
		TotalBackspaces int `json:"totalBackspaces"`
	} `json:"gross"`
}

type TypingSessionHeader struct {
	RecordVersion  int                 `json:"recordVersion"`
	Activity       Activity            `json:"activity"`
	ID             *string             `json:"id"`
	StartTimestamp *int64              `json:"startTimestamp"`
	EndTimestamp   *int64              `json:"endTimestamp"`
	Configuration  TypingConfiguration `json:"configuration"`
	Reason         EndReason           `json:"reason"`
}

type TypingSessionBody struct {
	Text         *string              `json:"text"`
	Typed        *string              `json:"typed"`
	TimeLine     []TimeLineSnapshot   `json:"timeLine"`
	PauseEvent   []PauseSegment       `json:"pauseEvent"`
	MistakeEvent []Mistake            `json:"mistakeEvent"`
	KeyEvent     []KeyStroke          `json:"keyEvent"`
	Summary      TypingSessionSummary `json:"summary"`
}

type TypingSession struct {
	Header TypingSessionHeader `json:"header"`
	Body   TypingSessionBody   `json:"body"`
}
