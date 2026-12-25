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

func TestRandomBreedImage(t *testing.T) {
	cases := []struct {
		params map[string]string
		folder string
	}{
		{map[string]string{"breed1": "hound"}, "/breeds/hound-"},
		{map[string]string{"breed1": "HOUND", "breed2": "Basset"}, "/breeds/hound-basset/"},
		{map[string]string{"breed1": "houndx"}, "/breeds/houndx/"},
	}
	for _, c := range cases {
		for range 20 {
			status, body := call(t, awstest.DogBucket(), c.params)
			images := strs(body["message"])
			if status != 200 || len(images) != 1 || !strings.Contains(images[0], c.folder) {
				t.Fatalf("%v: got %d %v, want one image from %s", c.params, status, body, c.folder)
			}
		}
	}
}

// These used to panic (rand.Intn(0)) and give API Gateway's 502.
func TestUnknownBreedsGive404(t *testing.T) {
	for _, params := range []map[string]string{{"breed1": "nope"}, {"breed1": "h"}} {
		status, body := call(t, awstest.DogBucket(), params)
		wantError(t, params, status, body, 404, "Breed not found (main breed does not exist)")
	}
	params := map[string]string{"breed1": "hound", "breed2": "nope"}
	status, body := call(t, awstest.DogBucket(), params)
	wantError(t, params, status, body, 404, "Breed not found (sub breed does not exist)")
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
