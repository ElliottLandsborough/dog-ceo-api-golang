package index

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/aws/awstest"
	"github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/check"
)

func TestBuild(t *testing.T) {
	idx := Build([]string{
		"pug/p2.jpg",
		"hound-afghan/h1.jpg",
		"hound-afghan/h2.JPG",
		"hound-basset/b1.jpeg",
		"affenpinscher/a1.jpg",
		// Skipped:
		"pug/notes.txt",
		"pug/.jpg",
		"pug/sub/deeper.jpg",
		"toplevel.jpg",
		"Hound-afghan/upper.jpg",
		"bull-terrier-staffy/x.jpg",
		"bad_name/x.jpg",
		"empty-/x.jpg",
	}, "cdn/")

	check.Equal(t, []string{"cdn/affenpinscher/a1.jpg", "cdn/hound-afghan/h1.jpg", "cdn/hound-afghan/h2.JPG", "cdn/hound-basset/b1.jpeg", "cdn/pug/p2.jpg"}, idx.URLs)
	check.Equal(t, []string{"affenpinscher", "hound", "pug"}, idx.MainBreeds)
	check.Equal(t, map[string][]string{"affenpinscher": {}, "hound": {"afghan", "basset"}, "pug": {}}, idx.SubBreeds)
	check.Equal(t, map[string][]int{"affenpinscher": {0}, "hound": {1, 2, 3}, "pug": {4}}, idx.MainImages)
	check.Equal(t, map[string]map[string][]int{"hound": {"afghan": {1, 2}, "basset": {3}}}, idx.SubImages)
}

func TestBuildEmpty(t *testing.T) {
	idx := Build(nil, "cdn/")
	check.Equal(t, 0, len(idx.URLs))
	check.Equal(t, 0, len(idx.MainBreeds))
}

// clock is a settable time source.
type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func TestSourceCachesForTTL(t *testing.T) {
	bucket := awstest.DogBucket()
	c := &clock{t: time.Unix(0, 0)}
	s := NewSource(bucket, "bucket", "cdn/", 10*time.Minute)
	s.now = c.now

	first, err := s.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	calls := bucket.Calls
	check.True(t, calls > 0, "the first Get lists the bucket")
	check.Equal(t, []string{"affenpinscher", "hound", "houndx"}, first.MainBreeds)

	c.t = c.t.Add(9 * time.Minute)
	again, _ := s.Get(context.Background())
	check.True(t, again == first, "within the TTL the same index is returned")
	check.Equal(t, calls, bucket.Calls, "within the TTL the bucket is not listed again")

	bucket.Keys = append(bucket.Keys, "pug/p1.jpg")
	c.t = c.t.Add(2 * time.Minute)
	fresh, _ := s.Get(context.Background())
	check.True(t, bucket.Calls > calls, "after the TTL the bucket is listed again")
	check.Equal(t, []string{"affenpinscher", "hound", "houndx", "pug"}, fresh.MainBreeds)
}

func TestSourceKeepsOldIndexWhenRefreshFails(t *testing.T) {
	bucket := awstest.DogBucket()
	c := &clock{t: time.Unix(0, 0)}
	s := NewSource(bucket, "bucket", "cdn/", time.Minute)
	s.now = c.now

	first, _ := s.Get(context.Background())
	bucket.Err = errors.New("slow down")
	c.t = c.t.Add(2 * time.Minute)

	stale, err := s.Get(context.Background())
	check.True(t, err == nil, "a failed refresh with an old index is not an error")
	check.True(t, stale == first, "the old index is still served")

	calls := bucket.Calls
	s.Get(context.Background())
	check.Equal(t, calls, bucket.Calls, "after a failed refresh the next try waits for the TTL")
}

func TestSourceFailsWithNoIndex(t *testing.T) {
	bucket := awstest.DogBucket()
	bucket.Err = errors.New("access denied")
	s := NewSource(bucket, "bucket", "cdn/", time.Minute)

	_, err := s.Get(context.Background())
	check.True(t, err != nil, "no index and a failed listing is an error")
}
