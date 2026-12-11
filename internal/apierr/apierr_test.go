package apierr

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() { gin.SetMode(gin.TestMode) }

func writeAndDecode(t *testing.T, err error) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/x", nil)
	Write(c, err)
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v (%q)", err, rec.Body.String())
	}
	return rec, body
}

// U-ERR-1
func TestWriteAPIError(t *testing.T) {
	t.Parallel()
	rec, body := writeAndDecode(t, ProviderError("upstream_status", 500))
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("content-type = %q", ct)
	}
	if len(body) != 1 {
		t.Errorf("envelope must only contain \"error\": %v", body)
	}
	e := body["error"].(map[string]any)
	if e["code"] != "PROVIDER_ERROR" || e["message"] == "" {
		t.Errorf("unexpected error object: %v", e)
	}
	d := e["details"].(map[string]any)
	if d["reason"] != "upstream_status" || d["upstreamStatus"] != float64(500) {
		t.Errorf("unexpected details: %v", d)
	}
}

func TestWriteOmitsEmptyDetails(t *testing.T) {
	t.Parallel()
	_, body := writeAndDecode(t, fmt.Errorf("wrapped: %w", RouteNotFound()))
	e := body["error"].(map[string]any)
	if e["code"] != "ROUTE_NOT_FOUND" {
		t.Errorf("code = %v", e["code"])
	}
	if _, ok := e["details"]; ok {
		t.Errorf("details must be omitted when empty: %v", e)
	}
	if len(e) != 2 {
		t.Errorf("unexpected keys: %v", e)
	}
}

// U-ERR-2
func TestWriteGenericError(t *testing.T) {
	t.Parallel()
	rec, body := writeAndDecode(t, errors.New("secret /var/lib/db path exploded"))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	e := body["error"].(map[string]any)
	if e["code"] != "INTERNAL_ERROR" {
		t.Errorf("code = %v", e["code"])
	}
	if strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("internal error message leaked: %s", rec.Body.String())
	}
}

func TestConstructorsStatusAndCode(t *testing.T) {
	t.Parallel()
	cases := []struct {
		err    *Error
		status int
		code   Code
	}{
		{InvalidJSON(), 400, CodeInvalidJSON},
		{PayloadTooLarge(65536), 413, CodePayloadTooLarge},
		{UnknownFavoriteType(), 400, CodeUnknownFavoriteType},
		{Validation(nil), 400, CodeValidation},
		{InvalidVersion("kjv", []string{"rv1960", "nvi"}), 400, CodeInvalidVersion},
		{TopicNotFound("love"), 404, CodeTopicNotFound},
		{FavoriteNotFound("x"), 404, CodeFavoriteNotFound},
		{ProviderError("network", 0), 502, CodeProviderError},
		{ProviderTimeout("5s"), 504, CodeProviderTimeout},
		{StorageWriteFailed("x"), 500, CodeStorageWriteFailed},
		{RouteNotFound(), 404, CodeRouteNotFound},
		{MethodNotAllowed(), 405, CodeMethodNotAllowed},
		{Internal(), 500, CodeInternal},
	}
	for _, tc := range cases {
		if tc.err.Status != tc.status || tc.err.Code != tc.code || tc.err.Message == "" {
			t.Errorf("%s: got status %d code %s message %q", tc.code, tc.err.Status, tc.err.Code, tc.err.Message)
		}
	}
	if _, ok := ProviderError("network", 0).Details["upstreamStatus"]; ok {
		t.Error("upstreamStatus must be omitted when 0")
	}
}

// details.fallback (contract §5, E8–E11 with fallback): added on a copy, the
// Bible API status, code and details stay as they were.
func TestWithFallback(t *testing.T) {
	t.Parallel()
	base := ProviderError("invalid_payload", 0)
	fb := map[string]any{"provider": "bolls.life", "reason": "upstream_status", "upstreamStatus": 503}
	got := base.WithFallback(fb)
	if got.Status != 502 || got.Code != CodeProviderError || got.Message != base.Message || got.Details["reason"] != "invalid_payload" {
		t.Errorf("unexpected error %+v", got)
	}
	if _, ok := base.Details["fallback"]; ok {
		t.Error("WithFallback must not modify the original error")
	}
	_, body := writeAndDecode(t, got)
	d := body["error"].(map[string]any)["details"].(map[string]any)
	f, ok := d["fallback"].(map[string]any)
	if !ok || f["provider"] != "bolls.life" || f["reason"] != "upstream_status" || f["upstreamStatus"] != float64(503) || len(d) != 2 {
		t.Errorf("unexpected details: %v", d)
	}

	timeout := ProviderTimeout("5s").WithFallback(map[string]any{"provider": "bolls.life", "reason": "timeout", "timeout": "5s"})
	if timeout.Status != 504 || timeout.Code != CodeProviderTimeout || timeout.Details["timeout"] != "5s" || timeout.Details["fallback"] == nil {
		t.Errorf("unexpected timeout error %+v", timeout)
	}
}
