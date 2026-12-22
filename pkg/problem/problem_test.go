package problem

import (
	"errors"
	"net/http"
	"testing"
)

func TestFrom(t *testing.T) {
	cause := errors.New("db down")
	p := Unavailable("mongo").Wrap(cause)
	if !errors.Is(p, cause) {
		t.Fatal("cause not unwrapped")
	}
	if got := From(p); got.Status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d", got.Status)
	}
	if got := From(cause); got.Status != http.StatusInternalServerError || got.Detail != "" || got.Error() != "internal" {
		t.Fatalf("internal leaked: %+v", got)
	}
}

func TestConstructors(t *testing.T) {
	cases := map[int]*Problem{
		400: BadRequest("bad", "x"), 401: Unauthorized("x"), 403: Forbidden("x"),
		404: NotFound("nf", "x"), 409: Conflict("c", "x"), 429: TooManyRequests(),
		422: Validation(map[string]string{"a": "required"}),
		413: PayloadTooLarge("x"), 415: UnsupportedMediaType("x"), 502: BadGateway("x"), 504: GatewayTimeout("x"),
	}
	for status, p := range cases {
		if p.Status != status || p.Error() == "" {
			t.Errorf("%d: %+v", status, p)
		}
	}
	if TooManyRequests().Error() != "rate_limited: too many requests" {
		t.Error("unexpected message")
	}
}

func TestWithCode(t *testing.T) {
	p := Forbidden("x")
	if q := p.WithCode("step_up_required"); q.Code != "step_up_required" || p.Code != "forbidden" {
		t.Fatal("WithCode must copy")
	}
}

func TestInvalid(t *testing.T) {
	if err := Invalid(map[string]string{}); err != nil {
		t.Fatalf("no field: %v", err)
	}
	if p := From(Invalid(map[string]string{"name": "required"})); p.Status != 422 || p.Fields["name"] != "required" {
		t.Fatalf("problem %+v", p)
	}
}
