//go:build unit

package unit

import (
	"fmt"
	"testing"

	"github.com/neowspack/docxer/core/logging"
)

func TestNew(t *testing.T) {
	logger := logging.New("trace-123")
	if logger == nil {
		t.Fatal("New returned nil")
	}
}

func TestInfo(t *testing.T) {
	logger := logging.New("trace-123")
	logger.Info("test.operation", map[string]interface{}{})
}

func TestInfoFields(t *testing.T) {
	logger := logging.New("trace-123")
	fields := map[string]interface{}{
		"key":   "value",
		"count": 42,
	}
	logger.Info("test.operation", fields)
}

func TestError(t *testing.T) {
	logger := logging.New("trace-123")
	logger.Error("test.error", fmt.Errorf("something broke"), nil)
}

func TestErrorFields(t *testing.T) {
	logger := logging.New("trace-123")
	fields := map[string]interface{}{
		"attempt": 3,
	}
	logger.Error("test.error", fmt.Errorf("something broke"), fields)
}

func TestTraceID(t *testing.T) {
	logger := logging.New("custom-trace-id")
	logger.Info("test.operation", map[string]interface{}{})
}

func TestEmptyTraceID(t *testing.T) {
	logger := logging.New("")
	if logger == nil {
		t.Fatal("New with empty trace ID returned nil")
	}
	logger.Info("test.operation", map[string]interface{}{})
}

func TestLoggerConcurrent(t *testing.T) {
	logger := logging.New("concurrent-test")
	t.Run("parallel", func(t *testing.T) {
		t.Parallel()
		for i := 0; i < 10; i++ {
			logger.Info("concurrent.op", map[string]interface{}{"i": i})
		}
	})
	t.Run("parallel2", func(t *testing.T) {
		t.Parallel()
		for i := 0; i < 10; i++ {
			logger.Info("concurrent.op2", map[string]interface{}{"j": i})
		}
	})
}

func TestLoggerEmptyOp(t *testing.T) {
	logger := logging.New("trace")
	logger.Info("", map[string]interface{}{})
}

func TestInfoWithEmptyFields(t *testing.T) {
	logger := logging.New("trace-1")
	logger.Info("op.nil", map[string]interface{}{})
}

func TestErrorWithNilFields(t *testing.T) {
	logger := logging.New("trace-2")
	logger.Error("op.error", fmt.Errorf("test error"), nil)
}

func TestErrorWithEmptyFields(t *testing.T) {
	logger := logging.New("trace-3")
	fields := map[string]interface{}{}
	logger.Error("op.error", fmt.Errorf("test error"), fields)
}

func TestLoggerMultipleInfos(t *testing.T) {
	logger := logging.New("multi")
	for i := 0; i < 5; i++ {
		logger.Info("multi.op", map[string]interface{}{"index": i})
	}
}
