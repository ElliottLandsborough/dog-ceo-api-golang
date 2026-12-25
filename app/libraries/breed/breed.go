// Package lib has the rules for breed names and {count} path segments.
package lib

import (
	"errors"
	"strconv"
	"strings"
)

// MaxCount is the most images a {count} route returns.
const MaxCount = 1000

// MaxNameLength is the longest breed or sub-breed name accepted.
const MaxNameLength = 64

// Errors for breeds that do not exist. The response package turns them into
// the API's 404 messages.
var (
	ErrMainBreedNotFound = errors.New("Breed not found (main breed does not exist)")
	ErrSubBreedNotFound  = errors.New("Breed not found (sub breed does not exist)")
	ErrNoSubBreeds       = errors.New("Breed not found (no sub breeds exist for this main breed)")
)

// NormaliseBreed lowercases a breed or sub-breed name from the URL. Names are
// 1 to MaxNameLength ASCII letters; anything else is reported as not ok.
func NormaliseBreed(name string) (string, bool) {
	if name == "" || len(name) > MaxNameLength {
		return "", false
	}
	for _, c := range name {
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') {
			return "", false
		}
	}
	return strings.ToLower(name), true
}

// ParseCount reads a {count} path segment. Only plain digits count; anything
// else (empty, zero, negative, a sign, letters, too big for an int) gives 1.
// The result is capped at MaxCount.
func ParseCount(count string) int {
	if count == "" || strings.Trim(count, "0123456789") != "" {
		return 1
	}
	i, err := strconv.Atoi(count)
	if err != nil || i < 1 {
		return 1
	}
	return min(i, MaxCount)
}
