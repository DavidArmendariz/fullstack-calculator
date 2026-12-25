package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"

	"fullstack-calculator/backend/internal/calculator"
)

type calculateRequest struct {
	Expression string
	Options    calculator.Options
}

var allowedFields = map[string]bool{"expression": true, "rounding": true, "decimalPlaces": true}

func malformed(format string, args ...any) *apiError {
	return &apiError{status: http.StatusBadRequest, code: CodeMalformedRequest, message: fmt.Sprintf(format, args...)}
}

func decodeCalculateRequest(w http.ResponseWriter, r *http.Request, maxBytes int64) (calculateRequest, error) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return calculateRequest{}, &apiError{status: http.StatusRequestEntityTooLarge, code: CodePayloadTooLarge, message: fmt.Sprintf("request body is larger than %d bytes", maxBytes)}
		}
		return calculateRequest{}, malformed("request body could not be read")
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return calculateRequest{}, malformed("request body is empty")
	}

	fields, err := decodeObject(body)
	if err != nil {
		return calculateRequest{}, err
	}
	if unknown := unknownFields(fields); len(unknown) > 0 {
		return calculateRequest{}, malformed("unknown field %s", strings.Join(unknown, ", "))
	}

	var req calculateRequest
	expression, present, valid := decodeField[string](fields, "expression")
	if !valid {
		return calculateRequest{}, malformed("field \"expression\" must be a string")
	}
	if !present {
		return calculateRequest{}, malformed("field \"expression\" is required")
	}
	req.Expression = expression

	invalidRounding := &apiError{status: http.StatusBadRequest, code: CodeInvalidRounding, message: "rounding must be \"half-even\" or \"half-up\""}
	rounding, present, valid := decodeField[string](fields, "rounding")
	if !valid {
		return calculateRequest{}, invalidRounding
	}
	if present {
		mode, ok := calculator.ParseRoundingMode(rounding)
		if !ok {
			return calculateRequest{}, invalidRounding
		}
		req.Options.Rounding = mode
	}

	invalidPlaces := &apiError{status: http.StatusBadRequest, code: CodeInvalidDecimalPlaces, message: fmt.Sprintf("decimalPlaces must be an integer between 0 and %d", calculator.MaxDecimalPlaces)}
	decimalPlaces, present, valid := decodeField[int](fields, "decimalPlaces")
	if !valid {
		return calculateRequest{}, invalidPlaces
	}
	if present {
		if decimalPlaces < 0 || decimalPlaces > calculator.MaxDecimalPlaces {
			return calculateRequest{}, invalidPlaces
		}
		req.Options.DecimalPlaces = &decimalPlaces
	}
	return req, nil
}

func decodeObject(body []byte) (map[string]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	var fields map[string]json.RawMessage
	if err := dec.Decode(&fields); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			return nil, malformed("request body must be a JSON object")
		}
		return nil, malformed("request body is not valid JSON")
	}
	if fields == nil {
		return nil, malformed("request body must be a JSON object")
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, malformed("request body must contain a single JSON object")
	}
	return fields, nil
}

func unknownFields(fields map[string]json.RawMessage) []string {
	var unknown []string
	for name := range fields {
		if !allowedFields[name] {
			unknown = append(unknown, fmt.Sprintf("%q", name))
		}
	}
	sort.Strings(unknown)
	return unknown
}

func decodeField[T any](fields map[string]json.RawMessage, name string) (value T, present, valid bool) {
	raw, ok := fields[name]
	if !ok || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return value, false, true
	}
	if err := json.Unmarshal(raw, &value); err != nil {
		return value, false, false
	}
	return value, true, true
}
