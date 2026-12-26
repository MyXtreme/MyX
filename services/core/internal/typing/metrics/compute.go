package metrics

// SchemaVersion is the version of the stored SessionMetrics: bump it when
// they change shape or meaning, so old rows can be recomputed.
const SchemaVersion = 1

// SessionMetrics is what the server stores and returns for a run. The run's
// id, times and configuration belong to the session itself, not here.
type SessionMetrics struct {
	SchemaVersion int     `json:"schemaVersion"`
	Summary       Summary `json:"summary"`
	Details       Details `json:"details"`
}

// ComputeMetrics computes every stored number of a validated session.
func ComputeMetrics(session FinishedSession) SessionMetrics {
	samples := ToSamples(session.TypingSession)
	idle := IdleSegments(session.Body.KeyEvent, FinalSample(samples).ElapsedMs)

	return SessionMetrics{
		SchemaVersion: SchemaVersion,
		Summary:       ComputeSummary(samples, idle),
		Details:       ComputeDetails(samples, idle, session.Body.MistakeEvent),
	}
}
