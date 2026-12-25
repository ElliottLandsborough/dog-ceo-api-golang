package lookup

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/aws/awstest"
	breed "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/breed"
)

func testBucket() *awstest.Bucket {
	return &awstest.Bucket{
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

func TestBreedImages(t *testing.T) {
	cases := []struct {
		params map[string]string
		want   []string
		err    error
	}{
		{map[string]string{"breed1": "hound"}, []string{"cdn/hound-afghan/h1.jpg", "cdn/hound-afghan/h2.jpg", "cdn/hound-basset/b1.jpg"}, nil},
		{map[string]string{"breed1": "HOUND"}, []string{"cdn/hound-afghan/h1.jpg", "cdn/hound-afghan/h2.jpg", "cdn/hound-basset/b1.jpg"}, nil},
		{map[string]string{"breed1": "hound", "breed2": "afghan"}, []string{"cdn/hound-afghan/h1.jpg", "cdn/hound-afghan/h2.jpg"}, nil},
		{map[string]string{"breed1": "Hound", "breed2": "AFGHAN"}, []string{"cdn/hound-afghan/h1.jpg", "cdn/hound-afghan/h2.jpg"}, nil},
		{map[string]string{"breed1": "houndx"}, []string{"cdn/houndx/x1.jpg"}, nil},
		{map[string]string{"breed1": "h"}, nil, breed.ErrMainBreedNotFound},
		{map[string]string{"breed1": "nope"}, nil, breed.ErrMainBreedNotFound},
		{map[string]string{"breed1": "hound!"}, nil, breed.ErrMainBreedNotFound},
		{map[string]string{"breed1": ""}, nil, breed.ErrMainBreedNotFound},
		{map[string]string{"breed1": "hound", "breed2": "nope"}, nil, breed.ErrSubBreedNotFound},
		{map[string]string{"breed1": "hound", "breed2": "af"}, nil, breed.ErrSubBreedNotFound},
		{map[string]string{"breed1": "hound", "breed2": "afghan!"}, nil, breed.ErrSubBreedNotFound},
		{map[string]string{"breed1": "nope", "breed2": "afghan"}, nil, breed.ErrMainBreedNotFound},
	}
	for _, c := range cases {
		got, err := BreedImages(context.Background(), testBucket(), "bucket", "cdn/", c.params)
		if !errors.Is(err, c.err) {
			t.Errorf("%v: err = %v, want %v", c.params, err, c.err)
		}
		if c.err == nil && !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v: got %v, want %v", c.params, got, c.want)
		}
	}
}

func TestBreedImagesReturnsS3Errors(t *testing.T) {
	bucket := testBucket()
	bucket.Err = errors.New("access denied")

	_, err := BreedImages(context.Background(), bucket, "bucket", "cdn/", map[string]string{"breed1": "hound"})
	if err == nil || errors.Is(err, breed.ErrMainBreedNotFound) {
		t.Fatalf("err = %v, want the S3 error", err)
	}
}

func TestBreedImagesReturnsS3ErrorsWhileListingImages(t *testing.T) {
	bucket := testBucket()
	bucket.Err = errors.New("slow down")
	bucket.FailAfter = 3 // the folder listing (3 pages of 2) succeeds

	_, err := BreedImages(context.Background(), bucket, "bucket", "cdn/", map[string]string{"breed1": "hound"})
	if err == nil || errors.Is(err, breed.ErrMainBreedNotFound) {
		t.Fatalf("err = %v, want the S3 error", err)
	}
}
