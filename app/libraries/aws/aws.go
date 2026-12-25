package lib

import (
	"context"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// S3API is the part of the S3 client this repo uses, so tests can pass a
// fake bucket (see awstest).
type S3API = s3.ListObjectsV2APIClient

// S3svc returns an S3 client for region. It takes its credentials from the
// AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY and AWS_SESSION_TOKEN environment
// variables, which Lambda (and sam local) always set. This avoids the SDK's
// config package, which would add SSO, STS and EC2 metadata modules that a
// Lambda function never uses.
func S3svc(region string) *s3.Client {
	creds := credentials.NewStaticCredentialsProvider(
		os.Getenv("AWS_ACCESS_KEY_ID"),
		os.Getenv("AWS_SECRET_ACCESS_KEY"),
		os.Getenv("AWS_SESSION_TOKEN"),
	)

	return s3.New(s3.Options{
		Region:      region,
		Credentials: aws.NewCredentialsCache(creds),
	})
}

// ObjectsV2InputGen generates a ListObjectsV2Input to be input into s3.
// S3 returns at most 1000 keys per call whatever MaxKeys says, so callers
// page through the results with ListObjects. An empty delimiter or prefix is
// left out of the request.
func ObjectsV2InputGen(bucket string, delimiter string, prefix string) *s3.ListObjectsV2Input {
	input := &s3.ListObjectsV2Input{
		Bucket:  aws.String(bucket),
		MaxKeys: aws.Int32(1000),
	}
	if delimiter != "" {
		input.Delimiter = aws.String(delimiter)
	}
	if prefix != "" {
		input.Prefix = aws.String(prefix)
	}

	return input
}

// PrefixesToSlice converts listObjectsV2Output response with prefixes to string slice
func PrefixesToSlice(response *s3.ListObjectsV2Output) []string {
	prefixes := []string{}

	for _, c := range response.CommonPrefixes {
		prefixes = append(prefixes, strings.TrimRight(aws.ToString(c.Prefix), "/"))
	}

	return prefixes
}

// ObjectsToSlice converts listObjectsV2Output response with objects to string slice
func ObjectsToSlice(response *s3.ListObjectsV2Output) []string {
	objects := []string{}

	for _, c := range response.Contents {
		objects = append(objects, aws.ToString(c.Key))
	}

	return objects
}

// ListObjects lists every object under prefix, following S3's pages, and
// returns the common prefixes (folders, when delimiter is "/") and the keys.
func ListObjects(ctx context.Context, svc S3API, bucket string, delimiter string, prefix string) (prefixes []string, keys []string, err error) {
	pages := s3.NewListObjectsV2Paginator(svc, ObjectsV2InputGen(bucket, delimiter, prefix))

	for pages.HasMorePages() {
		output, err := pages.NextPage(ctx)
		if err != nil {
			return nil, nil, err
		}

		prefixes = append(prefixes, PrefixesToSlice(output)...)
		keys = append(keys, ObjectsToSlice(output)...)
	}

	return prefixes, keys, nil
}
