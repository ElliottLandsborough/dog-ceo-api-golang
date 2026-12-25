package lib

import (
	"errors"
	"fmt"
	"testing"

	"github.com/aws/aws-lambda-go/events"

	breed "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/breed"
	"github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/check"
)

func TestSuccess(t *testing.T) {
	r := Success([]string{"a", "b"})
	check.Equal(t, 200, r.StatusCode)
	check.Equal(t, "application/json", r.Headers["Content-Type"])
	check.Equal(t, `{"message":["a","b"],"status":"success"}`, r.Body)

	check.Equal(t, `{"message":"a","status":"success"}`, Success("a").Body)
	check.Equal(t, `{"message":{"hound":["afghan"],"pug":[]},"status":"success"}`, Success(map[string][]string{"pug": {}, "hound": {"afghan"}}).Body)
}

func TestError(t *testing.T) {
	r := Error(404, "Not found")
	check.Equal(t, 404, r.StatusCode)
	check.Equal(t, `{"status":"error","message":"Not found","code":404}`, r.Body)

	r = InvalidBreed(404, "nope", "bull%20dog")
	check.Equal(t, `{"status":"error","message":"nope","code":404,"invalid_breed":"bull%20dog"}`, r.Body)
}

func TestNoData(t *testing.T) {
	r := NoData("No images available")
	check.Equal(t, 500, r.StatusCode)
	check.Equal(t, `{"message":"No images available","status":"error"}`, r.Body)
}

func TestFromError(t *testing.T) {
	for _, known := range []error{breed.ErrMainBreedNotFound, breed.ErrSubBreedNotFound, breed.ErrNoSubBreeds} {
		r := FromError(fmt.Errorf("looking up hound: %w", known))
		check.Equal(t, 404, r.StatusCode)
		check.Equal(t, `{"status":"error","message":"`+known.Error()+`","code":404}`, r.Body, "the wrapping text is not shown")
	}

	r := FromError(errors.New("secret bucket name"))
	check.Equal(t, 500, r.StatusCode)
	check.Equal(t, `{"status":"error","message":"Internal server error","code":500}`, r.Body)
}

func TestWithHeaders(t *testing.T) {
	cases := map[string]string{
		"/breeds/list/all":             CachePublic,
		"/breed/hound/images":          CachePublic,
		"/breeds/image/random":         CacheNone,
		"/breed/hound/images/random/3": CacheNone,
		"/":                            CacheNone,
		"/nope":                        CacheNone,
		"/breedsx":                     CacheNone,
	}
	for path, want := range cases {
		r := WithHeaders(Success("x"), path)
		check.Equal(t, want, r.Headers["Cache-Control"], path)
		check.Equal(t, "nosniff", r.Headers["X-Content-Type-Options"], path)
		check.Equal(t, "*", r.Headers["Access-Control-Allow-Origin"], path)
		check.Equal(t, "application/json", r.Headers["Content-Type"], path)
	}

	r := WithHeaders(events.APIGatewayProxyResponse{StatusCode: 204}, "/")
	check.Equal(t, CacheNone, r.Headers["Cache-Control"], "a response with no headers gets them")
}
