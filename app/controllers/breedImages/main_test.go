package main

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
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

const cdn = "https://images.dog.ceo/breeds/"

func TestListsBreedImages(t *testing.T) {
	cases := []struct {
		params map[string]string
		want   []string
	}{
		{map[string]string{"breed1": "hound"}, []string{cdn + "hound-afghan/h1.jpg", cdn + "hound-afghan/h2.jpg", cdn + "hound-basset/b1.jpg"}},
		{map[string]string{"breed1": "HoUnD"}, []string{cdn + "hound-afghan/h1.jpg", cdn + "hound-afghan/h2.jpg", cdn + "hound-basset/b1.jpg"}},
		{map[string]string{"breed1": "hound", "breed2": "afghan"}, []string{cdn + "hound-afghan/h1.jpg", cdn + "hound-afghan/h2.jpg"}},
		{map[string]string{"breed1": "houndx"}, []string{cdn + "houndx/x1.jpg"}},
	}
	for _, c := range cases {
		status, body := call(t, awstest.DogBucket(), c.params)
		if status != 200 || body["status"] != "success" || !reflect.DeepEqual(strs(body["message"]), c.want) {
			t.Errorf("%v: got %d %v", c.params, status, body)
		}
	}
}

func TestUnknownBreedsGive404(t *testing.T) {
	for _, params := range []map[string]string{{"breed1": "nope"}, {"breed1": "h"}, {"breed1": "hound!"}, {"breed1": "nope", "breed2": "afghan"}} {
		status, body := call(t, awstest.DogBucket(), params)
		wantError(t, params, status, body, 404, "Breed not found (main breed does not exist)")
	}
	for _, params := range []map[string]string{{"breed1": "hound", "breed2": "nope"}, {"breed1": "hound", "breed2": "af"}} {
		status, body := call(t, awstest.DogBucket(), params)
		wantError(t, params, status, body, 404, "Breed not found (sub breed does not exist)")
	}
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
