package check

import "testing"

// recorder captures failures instead of failing the real test.
type recorder struct {
	testing.TB
	failed bool
}

func (r *recorder) Helper()               {}
func (r *recorder) Errorf(string, ...any) { r.failed = true }

func TestChecks(t *testing.T) {
	cases := []struct {
		name string
		run  func(testing.TB)
		fail bool
	}{
		{"equal", func(tb testing.TB) { Equal(tb, []string{"a"}, []string{"a"}) }, false},
		{"not equal", func(tb testing.TB) { Equal(tb, []string{"a"}, []string{"b"}, "ctx") }, true},
		{"nil vs empty", func(tb testing.TB) { Equal(tb, []string{}, []string(nil)) }, true},
		{"true", func(tb testing.TB) { True(tb, true) }, false},
		{"not true", func(tb testing.TB) { True(tb, false) }, true},
		{"false", func(tb testing.TB) { False(tb, false) }, false},
		{"not false", func(tb testing.TB) { False(tb, true) }, true},
		{"contains", func(tb testing.TB) { Contains(tb, "hound", "ou") }, false},
		{"does not contain", func(tb testing.TB) { Contains(tb, "hound", "x") }, true},
		{"not contains", func(tb testing.TB) { NotContains(tb, "hound", "x") }, false},
		{"contains when it should not", func(tb testing.TB) { NotContains(tb, "hound", "ou") }, true},
	}
	for _, c := range cases {
		r := &recorder{TB: t}
		c.run(r)
		if r.failed != c.fail {
			t.Errorf("%s: failed = %v, want %v", c.name, r.failed, c.fail)
		}
	}
}
