package apperrors

import (
	"errors"
	"testing"
)

func TestErrorAndHelpers(t *testing.T) {
	root := errors.New("root")
	err := InvalidArgument("bad request", root)

	if err.Error() != "bad request" {
		t.Fatalf("unexpected error string: %s", err.Error())
	}
	if !errors.Is(err, root) {
		t.Fatalf("expected wrapped root error")
	}
	if !IsCode(err, CodeInvalidArgument) {
		t.Fatalf("expected invalid argument code")
	}
	if IsCode(err, CodeInternal) {
		t.Fatalf("did not expect internal code")
	}
}

func TestFactoriesProduceExpectedCodes(t *testing.T) {
	tests := []struct {
		name string
		err  *Error
		code Code
	}{
		{name: "not found", err: NotFound("nf", nil), code: CodeNotFound},
		{name: "conflict", err: Conflict("conflict", nil), code: CodeConflict},
		{name: "internal", err: Internal("internal", nil), code: CodeInternal},
		{name: "new", err: New(CodeInvalidArgument, "msg", nil), code: CodeInvalidArgument},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.err.Code != tc.code {
				t.Fatalf("expected code %s, got %s", tc.code, tc.err.Code)
			}
			if !IsCode(tc.err, tc.code) {
				t.Fatalf("IsCode mismatch for %s", tc.name)
			}
		})
	}
}

func TestIsCodeFalseForNonAppError(t *testing.T) {
	if IsCode(errors.New("plain"), CodeInternal) {
		t.Fatalf("expected false for non app error")
	}
}
