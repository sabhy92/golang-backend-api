package gateway

import (
	"errors"
	"sync"
	"time"
)

var ErrCircuitOpen = errors.New("circuit breaker is open")

type breakerState string

const (
	stateClosed   breakerState = "closed"
	stateOpen     breakerState = "open"
	stateHalfOpen breakerState = "half_open"
)

type CircuitBreaker struct {
	mu               sync.Mutex
	state            breakerState
	failureCount     int
	openUntil        time.Time
	halfOpenInFlight int
	failureThreshold int
	openFor          time.Duration
	halfOpenMax      int
}

func NewCircuitBreaker(cfg CircuitBreakerRuntime) *CircuitBreaker {
	return &CircuitBreaker{
		state:            stateClosed,
		failureThreshold: cfg.FailureThreshold,
		openFor:          cfg.OpenFor,
		halfOpenMax:      cfg.HalfOpenRequests,
	}
}

func (cb *CircuitBreaker) Allow(now time.Time) error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case stateClosed:
		return nil
	case stateOpen:
		if now.After(cb.openUntil) {
			cb.state = stateHalfOpen
			cb.halfOpenInFlight = 0
		} else {
			return ErrCircuitOpen
		}
	}
	if cb.state == stateHalfOpen {
		if cb.halfOpenInFlight >= cb.halfOpenMax {
			return ErrCircuitOpen
		}
		cb.halfOpenInFlight++
	}
	return nil
}

func (cb *CircuitBreaker) OnSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case stateClosed:
		cb.failureCount = 0
	case stateHalfOpen:
		cb.halfOpenInFlight--
		if cb.halfOpenInFlight < 0 {
			cb.halfOpenInFlight = 0
		}
		cb.failureCount = 0
		if cb.halfOpenInFlight == 0 {
			cb.state = stateClosed
		}
	}
}

func (cb *CircuitBreaker) OnFailure(now time.Time) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case stateClosed:
		cb.failureCount++
		if cb.failureCount >= cb.failureThreshold {
			cb.state = stateOpen
			cb.openUntil = now.Add(cb.openFor)
		}
	case stateHalfOpen:
		cb.halfOpenInFlight--
		if cb.halfOpenInFlight < 0 {
			cb.halfOpenInFlight = 0
		}
		cb.state = stateOpen
		cb.openUntil = now.Add(cb.openFor)
	}
}
