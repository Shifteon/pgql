package testutil

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func AssertEquality(t *testing.T, expected any, got any, opts ...cmp.Option) {
	t.Helper()
	if diff := cmp.Diff(expected, got, opts...); diff != "" {
		t.Errorf("Mismatch (-expected +got):\n%s", diff)
	}
}
