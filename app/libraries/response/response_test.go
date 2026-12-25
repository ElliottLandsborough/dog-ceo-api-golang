package lib

import (
	"errors"
	"fmt"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/stretchr/testify/assert"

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

	assert.Equal(t, wanted, response)
}

func TestBreedResponseOneDimensional(t *testing.T) {
	s := []string{"string1", "string2", "string3", "string4", "string5"}
	result := BreedResponseOneDimensional(s)

	assert.Equal(t, 200, result.StatusCode)

	expectedHeaders := map[string]string{
		"Content-Type": "application/json",
	}

	assert.Equal(t, expectedHeaders, result.Headers)

	expectedJSON := `{"message":["string1","string2","string3","string4","string5"],"status":"success"}`

	assert.Equal(t, expectedJSON, result.Body)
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

	assert.Equal(t, 200, result.StatusCode)

	expectedHeaders := map[string]string{
		"Content-Type": "application/json",
	}

	assert.Equal(t, expectedHeaders, result.Headers)

	expectedJSON := `{"message":{"breed1":["subbreed1","subbreed2"],"breed2":[]},"status":"success"}`

	assert.Equal(t, expectedJSON, result.Body)
}

func TestImageResponseOneDimensional(t *testing.T) {
	s := []string{"string1", "string2", "string3", "string4", "string5"}
	result := ImageResponseOneDimensional(s)

	assert.Equal(t, 200, result.StatusCode)

	expectedHeaders := map[string]string{
		"Content-Type": "application/json",
	}

	assert.Equal(t, expectedHeaders, result.Headers)

	expectedJSON := `{"message":["string1","string2","string3","string4","string5"],"status":"success"}`

	assert.Equal(t, expectedJSON, result.Body)
}

func TestErrorResponse(t *testing.T) {
	result := ErrorResponse(404, "Breed not found (main breed does not exist)")

	assert.Equal(t, 404, result.StatusCode)
	assert.Equal(t, `{"code":404,"message":"Breed not found (main breed does not exist)","status":"error"}`, result.Body)
}

func TestFromError(t *testing.T) {
	main := FromError(fmt.Errorf("looking up hound: %w", breed.ErrMainBreedNotFound))
	assert.Equal(t, 404, main.StatusCode)
	assert.Contains(t, main.Body, `"message":"Breed not found (main breed does not exist)"`)

	sub := FromError(breed.ErrSubBreedNotFound)
	assert.Equal(t, 404, sub.StatusCode)
	assert.Contains(t, sub.Body, `"message":"Breed not found (sub breed does not exist)"`)

	other := FromError(errors.New("access denied"))
	assert.Equal(t, 500, other.StatusCode)
	assert.Contains(t, other.Body, `"message":"Internal server error"`)
	assert.NotContains(t, other.Body, "access denied")
}
