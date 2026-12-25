package metrics

import (
	"bytes"
	"encoding/json"
	"math"
)

// SpeedValues holds every speed metric, indexed by SpeedMetricID.
type SpeedValues [numSpeedMetrics]float64

// MarshalJSON writes an object keyed by metric name, in SpeedMetricDefs
// order, like the TS Record. (A Go map would sort its keys instead.)
func (v SpeedValues) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for id, def := range SpeedMetricDefs {
		if id > 0 {
			buf.WriteByte(',')
		}
		name, _ := json.Marshal(def.Name)
		value, err := json.Marshal(v[id])
		if err != nil {
			return nil, err // NaN or ±Inf: JSON has no way to write them
		}
		buf.Write(name)
		buf.WriteByte(':')
		buf.Write(value)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// nearestEarlierSample is the sample nearest targetMs among those before
// beforeIndex. A binary search, as in the TS.
func nearestEarlierSample(samples []SpeedSample, beforeIndex int, targetMs float64) SpeedSample {
	maxIndex := beforeIndex - 1
	if targetMs <= 0 {
		return samples[0]
	}
	low, high := 0, maxIndex
	for low < high {
		mid := (low + high + 1) / 2 // `>>> 1` in JS
		if float64(samples[mid].ElapsedMs) <= targetMs {
			low = mid
		} else {
			high = mid - 1
		}
	}
	if low < maxIndex {
		next := samples[low+1]
		if float64(next.ElapsedMs)-targetMs < targetMs-float64(samples[low].ElapsedMs) {
			return next
		}
	}
	return samples[low]
}

// AnalyzeSpeed ports analyzeSpeed, returning only its summary: every metric
// at the end of the run. The per-sample series is for client charts and is
// not stored, so the server doesn't build it. Peak metrics still need
// every sample, because "best stretch so far" is a running maximum.
func AnalyzeSpeed(samples []SpeedSample, windows SpeedWindows) SpeedValues {
	rollingMs := windows.RollingWindowSec * 1000
	burstMs := windows.BurstWindowSec * 1000
	var best, point SpeedValues

	for i := 1; i < len(samples); i++ {
		to := samples[i]
		at := float64(to.ElapsedMs)
		for id, def := range SpeedMetricDefs {
			switch def.Scope {
			case Cumulative:
				point[id] = SpeedBetween(def, OriginSample, to)
			case Rolling:
				point[id] = SpeedBetween(def, nearestEarlierSample(samples, i, at-rollingMs), to)
			case Peak:
				momentary := SpeedBetween(def, nearestEarlierSample(samples, i, at-burstMs), to)
				best[id] = math.Max(best[id], momentary)
				point[id] = best[id]
			}
		}
	}
	// With no sample past the origin, every value stays 0, as in the TS.
	return point
}
