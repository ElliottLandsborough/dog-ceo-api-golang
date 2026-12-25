// Package check has the few test assertions this repo needs, so the tests
// use only the standard library.
package check

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func label(context []any) string {
	if len(context) == 0 {
		return ""
	}
	return fmt.Sprint(context...) + ": "
}

// Equal reports an error unless want and got are deeply equal.
func Equal(t testing.TB, want, got any, context ...any) {
	t.Helper()
	if !reflect.DeepEqual(want, got) {
		t.Errorf("%sgot %#v, want %#v", label(context), got, want)
	}
}

// True reports an error unless value is true.
func True(t testing.TB, value bool, context ...any) {
	t.Helper()
	if !value {
		t.Errorf("%sgot false, want true", label(context))
	}
}

// False reports an error unless value is false.
func False(t testing.TB, value bool, context ...any) {
	t.Helper()
	if value {
		t.Errorf("%sgot true, want false", label(context))
	}
}

// Contains reports an error unless s contains substr.
func Contains(t testing.TB, s, substr string, context ...any) {
	t.Helper()
	if !strings.Contains(s, substr) {
		t.Errorf("%s%q does not contain %q", label(context), s, substr)
	}
}

// NotContains reports an error if s contains substr.
func NotContains(t testing.TB, s, substr string, context ...any) {
	t.Helper()
	if strings.Contains(s, substr) {
		t.Errorf("%s%q contains %q", label(context), s, substr)
	}
}
