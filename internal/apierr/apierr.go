// Package apierr implements the common error envelope of the API
// (docs/contract.md §4 and §5).
package apierr

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Code is a stable, machine-readable error code.
type Code string

// Error codes from docs/contract.md §5.
const (
	CodeInvalidJSON         Code = "INVALID_JSON"
	CodePayloadTooLarge     Code = "PAYLOAD_TOO_LARGE"
	CodeUnknownFavoriteType Code = "UNKNOWN_FAVORITE_TYPE"
	CodeValidation          Code = "VALIDATION_ERROR"
	CodeInvalidVersion      Code = "INVALID_VERSION"
	CodeTopicNotFound       Code = "TOPIC_NOT_FOUND"
	CodeFavoriteNotFound    Code = "FAVORITE_NOT_FOUND"
	CodeProviderError       Code = "PROVIDER_ERROR"
	CodeProviderTimeout     Code = "PROVIDER_TIMEOUT"
	CodeStorageWriteFailed  Code = "STORAGE_WRITE_FAILED"
	CodeRouteNotFound       Code = "ROUTE_NOT_FOUND"
	CodeMethodNotAllowed    Code = "METHOD_NOT_ALLOWED"
	CodeInternal            Code = "INTERNAL_ERROR"
)

// Error is an API error that knows its HTTP status and envelope contents.
type Error struct {
	Status  int
	Code    Code
	Message string
	Details map[string]any
}

func (e *Error) Error() string { return string(e.Code) + ": " + e.Message }

// FieldIssue is one entry of details.fields in a VALIDATION_ERROR.
type FieldIssue struct {
	Field string `json:"field"`
	Issue string `json:"issue"`
}

// Body is the JSON shape of every error response.
type Body struct {
	Error BodyError `json:"error"`
}

// BodyError is the inner object of the envelope.
type BodyError struct {
	Code    Code           `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

// Write sends err as an error envelope and aborts the Gin chain. An *Error is
// written with its own status; anything else becomes 500 INTERNAL_ERROR and the
// raw cause is only logged, never exposed.
func Write(c *gin.Context, err error) {
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		slog.Error("unexpected error", "method", c.Request.Method, "path", c.Request.URL.Path, "error", err)
		apiErr = Internal()
	}
	body := Body{Error: BodyError{Code: apiErr.Code, Message: apiErr.Message}}
	if len(apiErr.Details) > 0 {
		body.Error.Details = apiErr.Details
	}
	c.AbortWithStatusJSON(apiErr.Status, body)
}

// Constructors for every documented error.

func InvalidJSON() *Error {
	return &Error{Status: http.StatusBadRequest, Code: CodeInvalidJSON,
		Message: "El cuerpo de la solicitud no es un objeto JSON válido."}
}

func PayloadTooLarge(maxBytes int64) *Error {
	return &Error{Status: http.StatusRequestEntityTooLarge, Code: CodePayloadTooLarge,
		Message: "El cuerpo de la solicitud supera el tamaño máximo permitido.",
		Details: map[string]any{"maxBytes": maxBytes}}
}

func UnknownFavoriteType() *Error {
	return &Error{Status: http.StatusBadRequest, Code: CodeUnknownFavoriteType,
		Message: "El campo type es obligatorio y debe ser \"topic\" o \"verse\".",
		Details: map[string]any{"allowed": []string{"topic", "verse"}}}
}

func Validation(fields []FieldIssue) *Error {
	if fields == nil {
		fields = []FieldIssue{}
	}
	return &Error{Status: http.StatusBadRequest, Code: CodeValidation,
		Message: "La solicitud contiene campos inválidos.",
		Details: map[string]any{"fields": fields}}
}

func InvalidVersion(received string, allowed []string) *Error {
	return &Error{Status: http.StatusBadRequest, Code: CodeInvalidVersion,
		Message: "La versión solicitada no es válida; use rv1960 o nvi.",
		Details: map[string]any{"received": received, "allowed": allowed}}
}

func TopicNotFound(topicID string) *Error {
	return &Error{Status: http.StatusNotFound, Code: CodeTopicNotFound,
		Message: "El tema solicitado no existe en el catálogo.",
		Details: map[string]any{"topicId": topicID}}
}

func FavoriteNotFound(id string) *Error {
	return &Error{Status: http.StatusNotFound, Code: CodeFavoriteNotFound,
		Message: "No existe un favorito con ese ID.",
		Details: map[string]any{"id": id}}
}

// ProviderError builds a 502; upstreamStatus is only included when > 0.
func ProviderError(reason string, upstreamStatus int) *Error {
	details := map[string]any{"reason": reason}
	if upstreamStatus > 0 {
		details["upstreamStatus"] = upstreamStatus
	}
	return &Error{Status: http.StatusBadGateway, Code: CodeProviderError,
		Message: "Bible API no respondió correctamente; inténtelo más tarde.",
		Details: details}
}

func ProviderTimeout(timeout string) *Error {
	return &Error{Status: http.StatusGatewayTimeout, Code: CodeProviderTimeout,
		Message: "Bible API no respondió dentro del tiempo de espera.",
		Details: map[string]any{"timeout": timeout}}
}

// WithFallback returns a copy of e whose details also carry "fallback", the
// outcome of the fallback provider after a failed Bible API attempt
// (docs/contract.md §5, E8–E11 with fallback). Status, code, message and the
// other details stay those of the Bible API failure; e is not modified.
func (e *Error) WithFallback(fallback map[string]any) *Error {
	out := *e
	out.Details = make(map[string]any, len(e.Details)+1)
	for k, v := range e.Details {
		out.Details[k] = v
	}
	out.Details["fallback"] = fallback
	return &out
}

func StorageWriteFailed(message string) *Error {
	return &Error{Status: http.StatusInternalServerError, Code: CodeStorageWriteFailed, Message: message}
}

func RouteNotFound() *Error {
	return &Error{Status: http.StatusNotFound, Code: CodeRouteNotFound,
		Message: "La ruta solicitada no existe."}
}

func MethodNotAllowed() *Error {
	return &Error{Status: http.StatusMethodNotAllowed, Code: CodeMethodNotAllowed,
		Message: "Método HTTP no permitido para esta ruta."}
}

func Internal() *Error {
	return &Error{Status: http.StatusInternalServerError, Code: CodeInternal,
		Message: "Error interno del servidor."}
}
