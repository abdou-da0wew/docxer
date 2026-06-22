//go:build unit

package unit

import (
	"testing"

	coreerrors "github.com/neowspack/docxer/core/errors"
)

func TestErrNew(t *testing.T) {
	err := coreerrors.New(coreerrors.ErrNotFound, "page not found")
	if err == nil {
		t.Fatal("New returned nil")
	}
	if err.Code != coreerrors.ErrNotFound {
		t.Errorf("Code: got %q, want %q", err.Code, coreerrors.ErrNotFound)
	}
	if err.Message != "page not found" {
		t.Errorf("Message: got %q, want %q", err.Message, "page not found")
	}
}

func TestErrorString(t *testing.T) {
	err := coreerrors.New(coreerrors.ErrInvalidInput, "invalid query")
	expected := "INVALID_INPUT: invalid query"
	if err.Error() != expected {
		t.Errorf("Error(): got %q, want %q", err.Error(), expected)
	}
}

func TestErrorCodes(t *testing.T) {
	if coreerrors.ErrNotFound != "NOT_FOUND" {
		t.Errorf("ErrNotFound: got %q, want %q", coreerrors.ErrNotFound, "NOT_FOUND")
	}
	if coreerrors.ErrInvalidInput != "INVALID_INPUT" {
		t.Errorf("ErrInvalidInput: got %q, want %q", coreerrors.ErrInvalidInput, "INVALID_INPUT")
	}
	if coreerrors.ErrCrawlFailed != "CRAWL_FAILED" {
		t.Errorf("ErrCrawlFailed: got %q, want %q", coreerrors.ErrCrawlFailed, "CRAWL_FAILED")
	}
	if coreerrors.ErrIndexFailed != "INDEX_FAILED" {
		t.Errorf("ErrIndexFailed: got %q, want %q", coreerrors.ErrIndexFailed, "INDEX_FAILED")
	}
	if coreerrors.ErrAIFailed != "AI_FAILED" {
		t.Errorf("ErrAIFailed: got %q, want %q", coreerrors.ErrAIFailed, "AI_FAILED")
	}
	if coreerrors.ErrInternal != "INTERNAL_ERROR" {
		t.Errorf("ErrInternal: got %q, want %q", coreerrors.ErrInternal, "INTERNAL_ERROR")
	}
}

func TestErrCodeNotFound(t *testing.T) {
	if coreerrors.ErrNotFound != "NOT_FOUND" {
		t.Errorf("ErrNotFound: got %q, want %q", coreerrors.ErrNotFound, "NOT_FOUND")
	}
}

func TestErrCodeInvalidInput(t *testing.T) {
	if coreerrors.ErrInvalidInput != "INVALID_INPUT" {
		t.Errorf("ErrInvalidInput: got %q, want %q", coreerrors.ErrInvalidInput, "INVALID_INPUT")
	}
}

func TestErrCodeCrawlFailed(t *testing.T) {
	if coreerrors.ErrCrawlFailed != "CRAWL_FAILED" {
		t.Errorf("ErrCrawlFailed: got %q, want %q", coreerrors.ErrCrawlFailed, "CRAWL_FAILED")
	}
}

func TestErrCodeIndexFailed(t *testing.T) {
	if coreerrors.ErrIndexFailed != "INDEX_FAILED" {
		t.Errorf("ErrIndexFailed: got %q, want %q", coreerrors.ErrIndexFailed, "INDEX_FAILED")
	}
}

func TestErrCodeAIFailed(t *testing.T) {
	if coreerrors.ErrAIFailed != "AI_FAILED" {
		t.Errorf("ErrAIFailed: got %q, want %q", coreerrors.ErrAIFailed, "AI_FAILED")
	}
}

func TestErrCodeInternal(t *testing.T) {
	if coreerrors.ErrInternal != "INTERNAL_ERROR" {
		t.Errorf("ErrInternal: got %q, want %q", coreerrors.ErrInternal, "INTERNAL_ERROR")
	}
}

func TestAppErrorImplementsError(t *testing.T) {
	err := coreerrors.New(coreerrors.ErrInternal, "something broke")
	var e error = err
	if e.Error() != "INTERNAL_ERROR: something broke" {
		t.Errorf("error interface: got %q, want %q", e.Error(), "INTERNAL_ERROR: something broke")
	}
}

func TestNewWithEmptyMessage(t *testing.T) {
	err := coreerrors.New(coreerrors.ErrInternal, "")
	if err == nil {
		t.Fatal("New with empty message returned nil")
	}
	if err.Message != "" {
		t.Errorf("Message should be empty, got %q", err.Message)
	}
}

func TestErrorStringFormat(t *testing.T) {
	err := coreerrors.New(coreerrors.ErrNotFound, "resource missing")
	expected := "NOT_FOUND: resource missing"
	if err.Error() != expected {
		t.Errorf("Error(): got %q, want %q", err.Error(), expected)
	}
}

func TestErrorCodeValue(t *testing.T) {
	err := coreerrors.New("CUSTOM_CODE", "custom message")
	if err.Code != "CUSTOM_CODE" {
		t.Errorf("Code: got %q, want %q", err.Code, "CUSTOM_CODE")
	}
}
