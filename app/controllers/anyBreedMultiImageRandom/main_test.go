package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/aws/aws-lambda-go/events"

	"github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/aws/awstest"
)

func request(params map[string]string) events.APIGatewayProxyRequest {
	return events.APIGatewayProxyRequest{PathParameters: params}
}

// call runs the handler and decodes the JSON body.
func call(t *testing.T, bucket *awstest.Bucket, params map[string]string) (int, map[string]any) {
	t.Helper()
	h := handler{svc: bucket, bucket: "bucket", cdnPrefix: "https://images.dog.ceo/breeds/"}
	res, err := h.handle(context.Background(), request(params))
	if err != nil {
		t.Fatalf("handler returned an error: %v", err)
	}
	if res.Headers["Content-Type"] != "application/json" {
		t.Errorf("Content-Type = %q", res.Headers["Content-Type"])
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
		t.Fatalf("body is not JSON: %v: %s", err, res.Body)
	}
	return res.StatusCode, body
}

// wantError checks an error response has the given status and message.
func wantError(t *testing.T, params map[string]string, status int, body map[string]any, code int, message string) {
	t.Helper()
	if status != code || body["status"] != "error" || body["message"] != message || body["code"] != float64(code) {
		t.Errorf("%v: got %d %v, want %d %q", params, status, body, code, message)
	}
}

// strs converts a decoded JSON array to []string.
func strs(v any) []string {
	out := []string{}
	for _, s := range v.([]any) {
		out = append(out, s.(string))
	}
	return out
}

func TestRandomImagesCount(t *testing.T) {
	// The fixture's folders hold 1 or 2 images, so "2" gives 1 or 2.
	cases := map[string][2]int{"": {1, 1}, "1": {1, 1}, "2": {1, 2}, "5000": {1, 2},
		// These used to return [] ("0") or panic ("-5"): now 1, as the readme says.
		"0": {1, 1}, "-5": {1, 1}, "+2": {1, 1}, "abc": {1, 1}}
	for count, bounds := range cases {
		for range 20 {
			status, body := call(t, awstest.DogBucket(), map[string]string{"count": count})
			images := strs(body["message"])
			if status != 200 || len(images) < bounds[0] || len(images) > bounds[1] {
				t.Fatalf("count %q: got %d %v, want %d to %d images", count, status, body, bounds[0], bounds[1])
			}
			for _, image := range images {
				if !strings.HasPrefix(image, "https://images.dog.ceo/breeds/") {
					t.Fatalf("count %q: bad URL %q", count, image)
				}
			}
		}
	}
}

func TestEmptyBucketGives500(t *testing.T) {
	status, body := call(t, &awstest.Bucket{}, nil)
	wantError(t, nil, status, body, 500, "Internal server error")
}

func TestS3ErrorWhileListingImagesGives500(t *testing.T) {
	bucket := awstest.DogBucket()
	bucket.Err = errors.New("slow down")
	bucket.FailAfter = 2 // the folder listing (2 pages) succeeds
	status, body := call(t, bucket, nil)
	wantError(t, nil, status, body, 500, "Internal server error")
}

func TestS3ErrorGives500(t *testing.T) {
	bucket := awstest.DogBucket()
	bucket.Err = errors.New("access denied")
	params := map[string]string{"breed1": "hound"}

	status, body := call(t, bucket, params)
	wantError(t, params, status, body, 500, "Internal server error")
	if strings.Contains(body["message"].(string), "access denied") {
		t.Error("the S3 error leaked into the response")
	}
}
