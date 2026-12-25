package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"fullstack-calculator/backend/internal/calculator"
)

const (
	CodeMalformedRequest     = "MALFORMED_REQUEST"
	CodePayloadTooLarge      = "PAYLOAD_TOO_LARGE"
	CodeInvalidRounding      = "INVALID_ROUNDING"
	CodeInvalidDecimalPlaces = "INVALID_DECIMAL_PLACES"
	CodeSyntaxError          = "SYNTAX_ERROR"
	CodeLimitExceeded        = "LIMIT_EXCEEDED"
	CodeDivisionByZero       = "DIVISION_BY_ZERO"
	CodeUndefined            = "UNDEFINED"
	CodeOutOfRange           = "OUT_OF_RANGE"
	CodeNotFound             = "NOT_FOUND"
	CodeMethodNotAllowed     = "METHOD_NOT_ALLOWED"
	CodeInternal             = "INTERNAL_ERROR"
)

type apiError struct {
	status   int
	code     string
	message  string
	position *int
}

func (e *apiError) Error() string {
	return e.code + ": " + e.message
}

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code     string `json:"code"`
	Message  string `json:"message"`
	Position *int   `json:"position,omitempty"`
}

var calculatorErrors = map[calculator.ErrorKind]struct {
	status int
	code   string
}{
	calculator.KindSyntax:         {http.StatusBadRequest, CodeSyntaxError},
	calculator.KindLimit:          {http.StatusBadRequest, CodeLimitExceeded},
	calculator.KindInvalidOption:  {http.StatusBadRequest, CodeMalformedRequest},
	calculator.KindDivisionByZero: {http.StatusUnprocessableEntity, CodeDivisionByZero},
	calculator.KindUndefined:      {http.StatusUnprocessableEntity, CodeUndefined},
	calculator.KindOutOfRange:     {http.StatusUnprocessableEntity, CodeOutOfRange},
}

func toAPIError(err error) *apiError {
	var apiErr *apiError
	if errors.As(err, &apiErr) {
		return apiErr
	}
	var calcErr *calculator.Error
	if errors.As(err, &calcErr) {
		if mapping, ok := calculatorErrors[calcErr.Kind]; ok {
			result := &apiError{status: mapping.status, code: mapping.code, message: calcErr.Message}
			if calcErr.Position != calculator.NoPosition {
				pos := calcErr.Position
				result.position = &pos
			}
			return result
		}
	}
	return &apiError{status: http.StatusInternalServerError, code: CodeInternal, message: "internal server error"}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	apiErr := toAPIError(err)
	recordErrorCode(r, apiErr.code)
	writeJSON(w, apiErr.status, errorBody{Error: errorDetail{Code: apiErr.code, Message: apiErr.message, Position: apiErr.position}})
}

func notFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, r, &apiError{status: http.StatusNotFound, code: CodeNotFound, message: "resource not found"})
}

func methodNotAllowed(allow string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allow)
		writeError(w, r, &apiError{status: http.StatusMethodNotAllowed, code: CodeMethodNotAllowed, message: r.Method + " is not allowed, use " + allow})
	}
}
