// Package awstest provides a fake S3 bucket for tests.
package awstest

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// Bucket is an in-memory S3 bucket that answers ListObjectsV2 like S3 does:
// it filters by prefix, groups keys into common prefixes by delimiter, and
// splits the results into pages of PageSize entries.
type Bucket struct {
	Keys      []string
	PageSize  int   // entries per page; 0 means 1000
	Err       error // returned by calls when set
	FailAfter int   // with Err: let this many calls succeed first
	Calls     int   // ListObjectsV2 calls made
}

// ListObjectsV2 lists the bucket's keys.
func (b *Bucket) ListObjectsV2(ctx context.Context, input *s3.ListObjectsV2Input, _ ...func(*s3.Options)) (*s3.ListObjectsV2Output, error) {
	b.Calls++
	if b.Err != nil && b.Calls > b.FailAfter {
		return nil, b.Err
	}

	prefix := aws.ToString(input.Prefix)
	delimiter := aws.ToString(input.Delimiter)

	// Each entry is a key, or a common prefix ending in the delimiter.
	seen := map[string]bool{}
	entries := []string{}
	for _, key := range b.Keys {
		if !strings.HasPrefix(key, prefix) {
			continue
		}
		entry := key
		if delimiter != "" {
			if i := strings.Index(key[len(prefix):], delimiter); i >= 0 {
				entry = key[:len(prefix)+i+len(delimiter)]
			}
		}
		if !seen[entry] {
			seen[entry] = true
			entries = append(entries, entry)
		}
	}
	sort.Strings(entries)

	start := 0
	if token := aws.ToString(input.ContinuationToken); token != "" {
		start, _ = strconv.Atoi(token)
	}
	size := b.PageSize
	if size <= 0 {
		size = 1000
	}
	end := min(start+size, len(entries))

	output := &s3.ListObjectsV2Output{IsTruncated: aws.Bool(end < len(entries))}
	if end < len(entries) {
		output.NextContinuationToken = aws.String(strconv.Itoa(end))
	}
	for _, entry := range entries[start:end] {
		if delimiter != "" && strings.HasSuffix(entry, delimiter) {
			output.CommonPrefixes = append(output.CommonPrefixes, types.CommonPrefix{Prefix: aws.String(entry)})
		} else {
			output.Contents = append(output.Contents, types.Object{Key: aws.String(entry)})
		}
	}

	return output, nil
}

// DogBucket returns a small bucket laid out like the real one, paged two
// entries at a time so callers must follow pages:
//
//	affenpinscher/  hound-afghan/  hound-basset/  houndx/
func DogBucket() *Bucket {
	return &Bucket{
		Keys: []string{
			"affenpinscher/a1.jpg",
			"hound-afghan/h1.jpg",
			"hound-afghan/h2.jpg",
			"hound-basset/b1.jpg",
			"houndx/x1.jpg",
		},
		PageSize: 2,
	}
}
