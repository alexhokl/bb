package command

import (
	"errors"
	"net/http"
	"testing"
)

func TestWithHTTPStatus(t *testing.T) {
	base := errors.New("undefined response type")

	if got := withHTTPStatus(base, nil); got != base {
		t.Errorf("without response: got %v, want %v", got, base)
	}

	got := withHTTPStatus(base, &http.Response{Status: "404 Not Found"})
	if want := "404 Not Found: undefined response type"; got.Error() != want {
		t.Errorf("got %q, want %q", got.Error(), want)
	}
	if !errors.Is(got, base) {
		t.Errorf("wrapped error does not match the original")
	}
}
