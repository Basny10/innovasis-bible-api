package provider

import (
	"errors"
	"testing"
)

func TestErrorMessageAndUnwrap(t *testing.T) {
	t.Parallel()
	cause := errors.New("cause")
	cases := []struct {
		err  *Error
		want string
	}{
		{&Error{Provider: NameBibleAPI, Kind: KindInvalidPayload, Ref: "rv1960 juan 15:16", Err: cause},
			"bible-api invalid_payload (rv1960 juan 15:16): cause"},
		{&Error{Provider: NameBolls, Kind: KindUpstreamStatus, UpstreamStatus: 503, Ref: "RV1960 43 15:16"},
			"bolls.life upstream_status (RV1960 43 15:16): upstream status 503"},
	}
	for _, tc := range cases {
		if got := tc.err.Error(); got != tc.want {
			t.Errorf("Error() = %q, want %q", got, tc.want)
		}
	}
	var wrapped error = cases[0].err
	if !errors.Is(wrapped, cause) {
		t.Error("Unwrap must expose the cause")
	}
}
