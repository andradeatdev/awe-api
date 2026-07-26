package httpx

import (
	"errors"
	"fmt"
	"net/http"
)

type AppError struct {
	Code    string
	Message string
	Status  int
	Details map[string]any
}

func (e AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func HandleError(w http.ResponseWriter, err error, defaultStatus int, defaultCode, defaultMessage string) {
	if appErr, ok := errors.AsType[AppError](err); ok {
		if len(appErr.Details) > 0 {
			ErrorWithDetails(w, appErr.Status, appErr.Code, appErr.Message, appErr.Details)
			return
		}
		Error(w, appErr.Status, appErr.Code, appErr.Message)
		return
	}
	Error(w, defaultStatus, defaultCode, defaultMessage)
}
