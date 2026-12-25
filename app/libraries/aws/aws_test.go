package lib

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/aws/awstest"
	"github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/check"
)

func TestS3svc(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "id")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "secret")
	t.Setenv("AWS_SESSION_TOKEN", "token")

	svc := S3svc("eu-west-1")
	check.Equal(t, "eu-west-1", svc.Options().Region)

	creds, err := svc.Options().Credentials.Retrieve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	check.Equal(t, "id", creds.AccessKeyID)
	check.Equal(t, "secret", creds.SecretAccessKey)
	check.Equal(t, "token", creds.SessionToken)
}

func TestObjectsV2InputGen(t *testing.T) {
	result := ObjectsV2InputGen("bucket", "/", "prefix")
	check.Equal(t, "bucket", aws.ToString(result.Bucket))
	check.Equal(t, "/", aws.ToString(result.Delimiter))
	check.Equal(t, "prefix", aws.ToString(result.Prefix))
	check.Equal(t, int32(1000), aws.ToInt32(result.MaxKeys))

	empty := ObjectsV2InputGen("bucket", "", "")
	check.True(t, empty.Delimiter == nil, "empty delimiter is left out")
	check.True(t, empty.Prefix == nil, "empty prefix is left out")
}

func TestPrefixesToSlice(t *testing.T) {
	output := &s3.ListObjectsV2Output{
		CommonPrefixes: []types.CommonPrefix{{Prefix: aws.String("Prefix1/")}, {Prefix: aws.String("Prefix2")}},
	}

	check.Equal(t, []string{"Prefix1", "Prefix2"}, PrefixesToSlice(output))
}

func TestObjectsToSlice(t *testing.T) {
	output := &s3.ListObjectsV2Output{
		Contents: []types.Object{{Key: aws.String("Object1")}, {Key: aws.String("Object2")}},
	}

	check.Equal(t, []string{"Object1", "Object2"}, ObjectsToSlice(output))
}

func TestListObjectsFollowsPages(t *testing.T) {
	bucket := &awstest.Bucket{
		Keys:     []string{"hound-afghan/1.jpg", "hound-afghan/2.jpg", "hound-basset/1.jpg", "pug/1.jpg", "pug/2.jpg"},
		PageSize: 2,
	}

	prefixes, keys, err := ListObjects(context.Background(), bucket, "testBucket", "/", "")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"hound-afghan", "hound-basset", "pug"}; !slices.Equal(prefixes, want) {
		t.Errorf("prefixes = %v, want %v", prefixes, want)
	}
	if len(keys) != 0 {
		t.Errorf("keys = %v, want none", keys)
	}
	if bucket.Calls != 2 {
		t.Errorf("calls = %d, want 2 pages", bucket.Calls)
	}

	bucket.Calls = 0
	_, keys, err = ListObjects(context.Background(), bucket, "testBucket", "", "hound-")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"hound-afghan/1.jpg", "hound-afghan/2.jpg", "hound-basset/1.jpg"}; !slices.Equal(keys, want) {
		t.Errorf("keys = %v, want %v", keys, want)
	}
	if bucket.Calls != 2 {
		t.Errorf("calls = %d, want 2 pages", bucket.Calls)
	}
}

func TestListObjectsReturnsErrors(t *testing.T) {
	bucket := &awstest.Bucket{Err: errors.New("access denied")}

	if _, _, err := ListObjects(context.Background(), bucket, "testBucket", "/", ""); err == nil {
		t.Fatal("want an error, got nil")
	}
}
