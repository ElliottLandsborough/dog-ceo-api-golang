package lib

import (
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/aws/aws-sdk-go/service/s3/s3iface"
)

// S3svc returns an s3 service
func S3svc(region string) (s3iface.S3API, error) {
	sess, err := session.NewSession(&aws.Config{
		Region: aws.String(region)},
	)

	svc := s3.New(sess)

	return svc, err
}

// ObjectsV2InputGen generates a ListObjectsV2Input to be input into s3.
// S3 returns at most 1000 keys per call whatever MaxKeys says, so callers
// page through the results with ListObjects.
func ObjectsV2InputGen(bucket string, delimeter string, prefix string) *s3.ListObjectsV2Input {
	input := &s3.ListObjectsV2Input{
		Bucket:    aws.String(bucket),
		Delimiter: aws.String(delimeter),
		Prefix:    aws.String(prefix),
		MaxKeys:   aws.Int64(1000),
	}

	return input
}

// PrefixesToSlice converts listObjectsV2Output response with prefixes to string slice
func PrefixesToSlice(response *s3.ListObjectsV2Output) []string {
	prefixes := []string{}

	// loop through aws result
	for _, c := range response.CommonPrefixes {
		prefix := strings.TrimRight(*c.Prefix, "/")
		prefixes = append(prefixes, prefix)
	}

	return prefixes
}

// ObjectsToSlice converts listObjectsV2Output response with prefixes to string slice
func ObjectsToSlice(response *s3.ListObjectsV2Output) []string {
	// slice of strings
	objects := []string{}

	// loop through results
	for _, c := range response.Contents {
		objects = append(objects, *c.Key)
	}

	return objects
}

// ListObjects lists every object under prefix, following S3's pages, and
// returns the common prefixes (folders, when delimiter is "/") and the keys.
func ListObjects(svc s3iface.S3API, bucket string, delimiter string, prefix string) (prefixes []string, keys []string, err error) {
	input := ObjectsV2InputGen(bucket, delimiter, prefix)

	for {
		output, err := svc.ListObjectsV2(input)
		if err != nil {
			return nil, nil, err
		}

		prefixes = append(prefixes, PrefixesToSlice(output)...)
		keys = append(keys, ObjectsToSlice(output)...)

		if !aws.BoolValue(output.IsTruncated) || output.NextContinuationToken == nil {
			return prefixes, keys, nil
		}

		input.ContinuationToken = output.NextContinuationToken
	}
}
