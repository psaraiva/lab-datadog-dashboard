package metrics

import "time"

// Recorder is the interface that abstracts metrics emission.
// *Client satisfies this interface.
type Recorder interface {
	IncrHTTPRequest(statusCode int, method, path string)
	RecordHTTPLatency(duration time.Duration, statusCode int, method, path string)
	IncrExternalAPIRequest(statusCode int)
}

// NopRecorder is a no-op implementation used as fallback when no recorder
// is present in the request context.
type NopRecorder struct{}

func (NopRecorder) IncrHTTPRequest(int, string, string)                  {}
func (NopRecorder) RecordHTTPLatency(time.Duration, int, string, string) {}
func (NopRecorder) IncrExternalAPIRequest(int)                           {}
