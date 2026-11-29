package apperror

import (
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
)

type AppError struct {
	Err  error
	Path string
}

func (e *AppError) Error() string {
	return e.Err.Error()
}

// Unwrap membuat errors.Is / errors.As tetap bisa menelusuri error asli
// di balik pembungkus AppError.
func (e *AppError) Unwrap() error {
	return e.Err
}

func Wrap(err error) error {
	if err == nil {
		return nil
	}

	if _, ok := err.(*AppError); ok {
		return err
	}

	_, file, line, ok := runtime.Caller(1)
	path := ""
	if ok {
		dir := filepath.Base(filepath.Dir(file))
		filename := filepath.Base(file)
		path = fmt.Sprintf("%s/%s:%d", dir, filename, line)
	}

	return &AppError{
		Err:  err,
		Path: path,
	}
}

func New(message string) error {
	_, file, line, ok := runtime.Caller(1)
	path := ""
	if ok {
		dir := filepath.Base(filepath.Dir(file))
		filename := filepath.Base(file)
		path = fmt.Sprintf("%s/%s:%d", dir, filename, line)
	}

	return &AppError{
		Err:  errors.New(message),
		Path: path,
	}
}

func GetPath(err error) string {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Path
	}
	return ""
}
