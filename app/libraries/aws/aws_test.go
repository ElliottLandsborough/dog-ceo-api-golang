package lib

import (
	"errors"
	"reflect"
	"testing"

	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/stretchr/testify/assert"

	"github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/aws/awstest"
)

func TestS3svc(t *testing.T) {
	svc, _ := S3svc("fsdfsadfas")

	expected := "*s3.S3"
	got := reflect.TypeOf(svc).String()

	assert.Equal(t, expected, got)
}

func TestObjectsV2InputGen(t *testing.T) {
	result := ObjectsV2InputGen("bucket", "delimeter", "prefix")

	assert.Equal(t, "*s3.ListObjectsV2Input", reflect.TypeOf(result).String())
}

func TestPrefixesToSlice(t *testing.T) {
	bucketName := "testBucket"
	Prefix1 := "Prefix1"
	Prefix2 := "Prefix2"

	output := &s3.ListObjectsV2Output{
		Name: &bucketName,
		CommonPrefixes: []*s3.CommonPrefix{
			{
				Prefix: &Prefix1,
			},
			{
				Prefix: &Prefix2,
			},
		},
	}

	got := PrefixesToSlice(output)

	expected := []string{Prefix1, Prefix2}

	assert.Equal(t, expected, got)
}

func TestObjectsToSlice(t *testing.T) {
	bucketName := "testBucket"
	expectedKey1 := "Object1"
	expectedKey2 := "Object2"

	output := &s3.ListObjectsV2Output{
		Name: &bucketName,
		Contents: []*s3.Object{
			{
				Key: &expectedKey1,
			},
			{
				Key: &expectedKey2,
			},
		},
	}

	expected := []string{expectedKey1, expectedKey2}

	assert.Equal(t, expected, ObjectsToSlice(output))
}

func TestListObjectsFollowsPages(t *testing.T) {
	bucket := &awstest.Bucket{
		Keys:     []string{"hound-afghan/1.jpg", "hound-afghan/2.jpg", "hound-basset/1.jpg", "pug/1.jpg", "pug/2.jpg"},
		PageSize: 2,
	}

	prefixes, keys, err := ListObjects(bucket, "testBucket", "/", "")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"hound-afghan", "hound-basset", "pug"}; !reflect.DeepEqual(prefixes, want) {
		t.Errorf("prefixes = %v, want %v", prefixes, want)
	}
	if len(keys) != 0 {
		t.Errorf("keys = %v, want none", keys)
	}
	if bucket.Calls != 2 {
		t.Errorf("calls = %d, want 2 pages", bucket.Calls)
	}

	bucket.Calls = 0
	_, keys, err = ListObjects(bucket, "testBucket", "", "hound-")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"hound-afghan/1.jpg", "hound-afghan/2.jpg", "hound-basset/1.jpg"}; !reflect.DeepEqual(keys, want) {
		t.Errorf("keys = %v, want %v", keys, want)
	}
	if bucket.Calls != 2 {
		t.Errorf("calls = %d, want 2 pages", bucket.Calls)
	}
}

func TestListObjectsReturnsErrors(t *testing.T) {
	bucket := &awstest.Bucket{Err: errors.New("access denied")}

	if _, _, err := ListObjects(bucket, "testBucket", "/", ""); err == nil {
		t.Fatal("want an error, got nil")
	}
}
