package logging

import (
	"context"
	"testing"
	"time"
)

func TestGetLogger_Singleton(t *testing.T) {
	logger1 := GetLogger()
	logger2 := GetLogger()

	if logger1 != logger2 {
		t.Error("GetLogger() should return the same instance (singleton pattern)")
	}

	if logger1 == nil {
		t.Error("GetLogger() should not return nil")
	}
}

func TestStartTiming_Structure(t *testing.T) {
	operation := "test_operation"
	userInput := "test_input"

	tc := StartTiming(operation, userInput)

	if tc == nil {
		t.Error("StartTiming() should not return nil")
	}

	if tc.start.IsZero() {
		t.Error("TimingContext.start should be set")
	}

	if tc.logger == nil {
		t.Error("TimingContext.logger should not be nil")
	}

	if tc.ctx == nil {
		t.Error("TimingContext.ctx should not be nil")
	}
}

func TestTimingContext_End(t *testing.T) {
	tc := &TimingContext{
		start:  time.Now(),
		logger: GetLogger(),
		ctx:    context.Background(),
	}

	// This should not panic
	tc.End("Test operation completed")
}

func TestTimingContext_EndWithError(t *testing.T) {
	tc := &TimingContext{
		start:  time.Now(),
		logger: GetLogger(),
		ctx:    context.Background(),
	}

	testErr := &testError{msg: "test error"}

	// This should not panic
	tc.EndWithError(testErr)
}

func TestLogUserAction(t *testing.T) {
	action := "test_action"
	userInput := "test_input"

	// This should not panic
	LogUserAction(action, userInput)
}

type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}