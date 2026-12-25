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

func TestListsSubBreeds(t *testing.T) {
	cases := map[string][]string{"hound": {"afghan", "basset"}, "HOUND": {"afghan", "basset"}, "affenpinscher": {}, "houndx": {}}
	for name, want := range cases {
		status, body := call(t, awstest.DogBucket(), map[string]string{"breed1": name})
		if status != 200 || !reflect.DeepEqual(strs(body["message"]), want) {
			t.Errorf("%s: got %d %v, want %v", name, status, body, want)
		}
	}
}

func TestUnknownBreedGives404(t *testing.T) {
	for _, name := range []string{"nope", "h", "hound!", ""} {
		params := map[string]string{"breed1": name}
		status, body := call(t, awstest.DogBucket(), params)
		wantError(t, params, status, body, 404, "Breed not found (main breed does not exist)")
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
