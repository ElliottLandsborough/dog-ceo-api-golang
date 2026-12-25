package lib

import (
	"strings"
	"testing"

	"github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/check"
)

func TestNormaliseBreed(t *testing.T) {
	for in, want := range map[string]string{"hound": "hound", "HOUND": "hound", "Hound": "hound", strings.Repeat("a", MaxNameLength): strings.Repeat("a", MaxNameLength)} {
		got, ok := NormaliseBreed(in)
		check.True(t, ok, in)
		check.Equal(t, want, got, in)
	}
	for _, in := range []string{"", "hound1", "hound-afghan", "hound/afghan", "../x", "h ound", "hünd", "\u212a", strings.Repeat("a", MaxNameLength+1)} {
		_, ok := NormaliseBreed(in)
		check.False(t, ok, in)
	}
}

func TestParseCount(t *testing.T) {
	cases := map[string]int{
		"1": 1, "3": 3, "0003": 3, "1000": 1000, "1001": 1000, "999999999999999999999999": 1,
		"": 1, "0": 1, "-5": 1, "+5": 1, "abc": 1, "5abc": 1, " 5": 1,
	}
	for in, want := range cases {
		check.Equal(t, want, ParseCount(in), in)
	}
}
