// Package index holds the breeds and image URLs found in the image bucket,
// so requests are answered from memory instead of listing S3 each time.
package index

import (
	"context"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	aws "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/aws"
	breed "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/breed"
)

// Index is every image in the bucket, grouped by breed.
type Index struct {
	// URLs holds every image URL; the other fields refer to images by
	// their position in it.
	URLs []string
	// MainBreeds lists the main breeds that have images, sorted.
	MainBreeds []string
	// SubBreeds maps each main breed to its sorted sub-breeds (empty, not
	// nil, when it has none).
	SubBreeds map[string][]string
	// MainImages maps each main breed to its images, sub-breeds included.
	MainImages map[string][]int
	// SubImages maps main breed, then sub-breed, to that sub-breed's images.
	SubImages map[string]map[string][]int
}

// Build makes an Index from the bucket's keys. A key is used when it is
// "<folder>/<file>.jpg" and the folder is a breed ("hound") or a breed and
// sub-breed ("hound-afghan") written in lowercase letters; anything else is
// skipped. Each URL is cdnPrefix followed by the key.
func Build(keys []string, cdnPrefix string) *Index {
	keys = append([]string(nil), keys...)
	sort.Strings(keys)

	idx := &Index{
		SubBreeds:  map[string][]string{},
		MainImages: map[string][]int{},
		SubImages:  map[string]map[string][]int{},
	}
	subSets := map[string]map[string]bool{}

	for _, key := range keys {
		main, sub, ok := parseKey(key)
		if !ok {
			continue
		}

		image := len(idx.URLs)
		idx.URLs = append(idx.URLs, cdnPrefix+key)
		idx.MainImages[main] = append(idx.MainImages[main], image)
		if subSets[main] == nil {
			subSets[main] = map[string]bool{}
		}
		if sub != "" {
			subSets[main][sub] = true
			if idx.SubImages[main] == nil {
				idx.SubImages[main] = map[string][]int{}
			}
			idx.SubImages[main][sub] = append(idx.SubImages[main][sub], image)
		}
	}

	for main, subs := range subSets {
		idx.MainBreeds = append(idx.MainBreeds, main)
		list := []string{}
		for sub := range subs {
			list = append(list, sub)
		}
		sort.Strings(list)
		idx.SubBreeds[main] = list
	}
	sort.Strings(idx.MainBreeds)

	return idx
}

// parseKey splits "hound-afghan/n02088094_1003.jpg" into "hound" and
// "afghan", and reports whether the key is a breed image.
func parseKey(key string) (main string, sub string, ok bool) {
	folder, file, found := strings.Cut(key, "/")
	if !found || strings.Contains(file, "/") {
		return "", "", false
	}
	if lower := strings.ToLower(file); len(file) <= len(".jpg") || (!strings.HasSuffix(lower, ".jpg") && !strings.HasSuffix(lower, ".jpeg")) {
		return "", "", false
	}

	main, sub, hasSub := strings.Cut(folder, "-")
	if !isName(main) || (hasSub && !isName(sub)) {
		return "", "", false
	}

	return main, sub, true
}

// isName reports whether s is already a valid, lowercase breed name.
func isName(s string) bool {
	name, ok := breed.NormaliseBreed(s)
	return ok && name == s
}

// Source loads the Index from the bucket and keeps it for TTL, so a warm
// Lambda lists the bucket once every TTL rather than on every request.
type Source struct {
	svc       aws.S3API
	bucket    string
	cdnPrefix string
	ttl       time.Duration
	now       func() time.Time

	mu       sync.Mutex
	index    *Index
	loadedAt time.Time
}

// NewSource returns a Source for bucket.
func NewSource(svc aws.S3API, bucket string, cdnPrefix string, ttl time.Duration) *Source {
	return &Source{svc: svc, bucket: bucket, cdnPrefix: cdnPrefix, ttl: ttl, now: time.Now}
}

// Get returns the Index, listing the bucket first if it has not been listed
// in the last TTL. If listing fails but an older Index exists, Get logs the
// error and keeps serving the older Index until the next TTL has passed.
func (s *Source) Get(ctx context.Context) (*Index, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.index != nil && s.now().Sub(s.loadedAt) < s.ttl {
		return s.index, nil
	}

	_, keys, err := aws.ListObjects(ctx, s.svc, s.bucket, "", "")
	if err != nil {
		if s.index != nil {
			log.Printf("refreshing the image index failed, still using the one from %s: %v", s.loadedAt.Format(time.RFC3339), err)
			s.loadedAt = s.now()
			return s.index, nil
		}
		return nil, err
	}

	s.index = Build(keys, s.cdnPrefix)
	s.loadedAt = s.now()

	return s.index, nil
}
