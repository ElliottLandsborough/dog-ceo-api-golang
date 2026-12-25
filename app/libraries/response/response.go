package lib

import (
	"encoding/json"
	"errors"
	"log"

	"github.com/aws/aws-lambda-go/events"

	breed "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/breed"
)

// returns a json response with status code
func jsonResponse(statusCode int, json string) events.APIGatewayProxyResponse {
	return events.APIGatewayProxyResponse{
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       json,
		StatusCode: statusCode,
	}
}

// BreedResponseOneDimensional returns a json response
func BreedResponseOneDimensional(data []string) events.APIGatewayProxyResponse {
	successData := map[string]interface{}{
		"status":  "success",
		"message": data,
	}

	resultJSON, _ := json.Marshal(successData)

	return jsonResponse(200, string(resultJSON))
}

// BreedResponseTwoDimensional returns a json response
func BreedResponseTwoDimensional(data map[string][]string) events.APIGatewayProxyResponse {
	successData := map[string]interface{}{
		"status":  "success",
		"message": data,
	}

	resultJSON, _ := json.Marshal(successData)

	return jsonResponse(200, string(resultJSON))
}

// ImageResponseOneDimensional returns a json response
func ImageResponseOneDimensional(data []string) events.APIGatewayProxyResponse {
	successData := map[string]interface{}{
		"status":  "success",
		"message": data,
	}

	resultJSON, _ := json.Marshal(successData)

	return jsonResponse(200, string(resultJSON))
}

// ErrorResponse returns the API's error JSON:
// {"status":"error","message":"...","code":404}.
func ErrorResponse(statusCode int, message string) events.APIGatewayProxyResponse {
	errorData := map[string]interface{}{
		"status":  "error",
		"message": message,
		"code":    statusCode,
	}

	resultJSON, _ := json.Marshal(errorData)

	return jsonResponse(statusCode, string(resultJSON))
}

// FromError turns an error into a response: 404 with the API's message for a
// breed that does not exist, otherwise 500 (and the error is logged).
func FromError(err error) events.APIGatewayProxyResponse {
	switch {
	case errors.Is(err, breed.ErrMainBreedNotFound):
		return ErrorResponse(404, breed.ErrMainBreedNotFound.Error())
	case errors.Is(err, breed.ErrSubBreedNotFound):
		return ErrorResponse(404, breed.ErrSubBreedNotFound.Error())
	default:
		log.Printf("error: %v", err)
		return ErrorResponse(500, "Internal server error")
	}
}
