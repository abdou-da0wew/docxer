package errors

import "fmt"

type Code string

const (
	ErrNotFound     Code = "NOT_FOUND"
	ErrInvalidInput Code = "INVALID_INPUT"
	ErrCrawlFailed  Code = "CRAWL_FAILED"
	ErrIndexFailed  Code = "INDEX_FAILED"
	ErrAIFailed     Code = "AI_FAILED"
	ErrInternal     Code = "INTERNAL_ERROR"
)

type AppError struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func New(code Code, msg string) *AppError {
	return &AppError{Code: code, Message: msg}
}
