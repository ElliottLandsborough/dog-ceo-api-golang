package lib

import (
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/stretchr/testify/assert"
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
