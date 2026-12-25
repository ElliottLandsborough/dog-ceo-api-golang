package lib

import (
	"errors"
	"fmt"
	"testing"

	"github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/check"
	"github.com/aws/aws-lambda-go/events"

	breed "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/breed"
)

func TestJsonResponse(t *testing.T) {
	statusCode := 418
	json := "{ \"name\":\"John\", \"age\":30, \"car\":null }"

	response := jsonResponse(statusCode, json)

	wanted := events.APIGatewayProxyResponse{
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       json,
		StatusCode: statusCode,
	}

	check.Equal(t, wanted, response)
}

func TestBreedResponseOneDimensional(t *testing.T) {
	s := []string{"string1", "string2", "string3", "string4", "string5"}
	result := BreedResponseOneDimensional(s)

	check.Equal(t, 200, result.StatusCode)

	expectedHeaders := map[string]string{
		"Content-Type": "application/json",
	}

	check.Equal(t, expectedHeaders, result.Headers)

	expectedJSON := `{"message":["string1","string2","string3","string4","string5"],"status":"success"}`

	check.Equal(t, expectedJSON, result.Body)
}

func TestBreedResponseTwoDimensional(t *testing.T) {
	s := map[string][]string{
		"breed1": []string{
			"subbreed1",
			"subbreed2",
		},
		"breed2": []string{},
	}

	result := BreedResponseTwoDimensional(s)

	check.Equal(t, 200, result.StatusCode)

	expectedHeaders := map[string]string{
		"Content-Type": "application/json",
	}

	check.Equal(t, expectedHeaders, result.Headers)

	expectedJSON := `{"message":{"breed1":["subbreed1","subbreed2"],"breed2":[]},"status":"success"}`

	check.Equal(t, expectedJSON, result.Body)
}

func TestImageResponseOneDimensional(t *testing.T) {
	s := []string{"string1", "string2", "string3", "string4", "string5"}
	result := ImageResponseOneDimensional(s)

	check.Equal(t, 200, result.StatusCode)

	expectedHeaders := map[string]string{
		"Content-Type": "application/json",
	}

	check.Equal(t, expectedHeaders, result.Headers)

	expectedJSON := `{"message":["string1","string2","string3","string4","string5"],"status":"success"}`

	check.Equal(t, expectedJSON, result.Body)
}

func TestErrorResponse(t *testing.T) {
	result := ErrorResponse(404, "Breed not found (main breed does not exist)")

	check.Equal(t, 404, result.StatusCode)
	check.Equal(t, `{"code":404,"message":"Breed not found (main breed does not exist)","status":"error"}`, result.Body)
}

func TestFromError(t *testing.T) {
	main := FromError(fmt.Errorf("looking up hound: %w", breed.ErrMainBreedNotFound))
	check.Equal(t, 404, main.StatusCode)
	check.Contains(t, main.Body, `"message":"Breed not found (main breed does not exist)"`)

	sub := FromError(breed.ErrSubBreedNotFound)
	check.Equal(t, 404, sub.StatusCode)
	check.Contains(t, sub.Body, `"message":"Breed not found (sub breed does not exist)"`)

	other := FromError(errors.New("access denied"))
	check.Equal(t, 500, other.StatusCode)
	check.Contains(t, other.Body, `"message":"Internal server error"`)
	check.NotContains(t, other.Body, "access denied")
}
