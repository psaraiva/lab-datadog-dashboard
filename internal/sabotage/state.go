package sabotage

import "sync/atomic"

// State holds the sabotage configuration for the fake external API.
// Use NewState to create an instance and inject it where needed.
type State struct {
	forcedCode atomic.Int32
}

// NewState returns a State with no forced code (random behaviour).
func NewState() *State {
	return &State{}
}

// SetCode forces every subsequent external API call to return the given HTTP
// status code. Pass 0 to revert to random distribution.
func (s *State) SetCode(code int) {
	s.forcedCode.Store(int32(code))
}

// GetCode returns the currently forced status code, or 0 if none is set.
func (s *State) GetCode() int {
	return int(s.forcedCode.Load())
}

// Reset clears the forced code — external API will respond randomly again.
func (s *State) Reset() {
	s.forcedCode.Store(0)
}
