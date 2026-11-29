package response

import (
	"encoding/json"
	"fmt"
	"manaduitnya-go/pkg/apperror"
	"net/http"
	"path/filepath"
	"runtime"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Path    string      `json:"path,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

func JSON(w http.ResponseWriter, status int, success bool, message string, path string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(APIResponse{
		Success: success,
		Message: message,
		Path:    path,
		Data:    data,
	})
}

func Success(w http.ResponseWriter, status int, message string, data interface{}) {
	JSON(w, status, true, message, "", data)
}

func Error(w http.ResponseWriter, status int, err error) {
	if err == nil {
		return
	}

	errPath := apperror.GetPath(err)

	if errPath == "" {
		_, file, line, ok := runtime.Caller(1)

		if ok {
			dir := filepath.Base(filepath.Dir(file))
			filename := filepath.Base(file)
			errPath = fmt.Sprintf("%s/%s:%d", dir, filename, line)
		}
	}

	JSON(w, status, false, err.Error(), errPath, nil)
}
