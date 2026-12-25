// Package lib builds the API's JSON responses. Structs, not maps, are used so
// the keys come out in the same order as the Rust API: message then status
// for successes, status, message, code for errors.
package lib

import (
	"encoding/json"
	"errors"
	"log"
	"strings"

	"github.com/aws/aws-lambda-go/events"

	breed "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/breed"
)

// Cache-Control values, as the Rust API sends them.
const (
	CacheNone   = "no-store"
	CachePublic = "public, max-age=300, s-maxage=600, stale-while-revalidate=30"
)

type success struct {
	Message any    `json:"message"`
	Status  string `json:"status"`
}

type failure struct {
	Status       string `json:"status"`
	Message      string `json:"message"`
	Code         int    `json:"code,omitempty"`
	InvalidBreed string `json:"invalid_breed,omitempty"`
}

// Success returns 200 with {"message": message, "status": "success"}.
// message is a string, a list or a map of breeds to sub-breeds.
func Success(message any) events.APIGatewayProxyResponse {
	return jsonResponse(200, success{Message: message, Status: "success"})
}

// Error returns {"status":"error","message":...,"code":...}.
func Error(statusCode int, message string) events.APIGatewayProxyResponse {
	return jsonResponse(statusCode, failure{Status: "error", Message: message, Code: statusCode})
}

// InvalidBreed is Error with the rejected breed value added, already made
// safe to echo by the caller.
func InvalidBreed(statusCode int, message string, invalid string) events.APIGatewayProxyResponse {
	return jsonResponse(statusCode, failure{Status: "error", Message: message, Code: statusCode, InvalidBreed: invalid})
}

// NoData returns the Rust API's 500 for an empty image bucket, which has no
// code field: {"message": message, "status": "error"}.
func NoData(message string) events.APIGatewayProxyResponse {
	return jsonResponse(500, success{Message: message, Status: "error"})
}

// FromError returns 404 with the API's message for the breed errors, and
// otherwise logs err and returns 500.
func FromError(err error) events.APIGatewayProxyResponse {
	for _, known := range []error{breed.ErrMainBreedNotFound, breed.ErrSubBreedNotFound, breed.ErrNoSubBreeds} {
		if errors.Is(err, known) {
			return Error(404, known.Error())
		}
	}
	log.Printf("error: %v", err)
	return Error(500, "Internal server error")
}

// WithHeaders adds the headers every response carries. Paths containing
// "/random" and paths outside /breed/ and /breeds/ are never cached; other
// breed data may be cached for a few minutes, errors included, as on dog.ceo.
func WithHeaders(r events.APIGatewayProxyResponse, path string) events.APIGatewayProxyResponse {
	if r.Headers == nil {
		r.Headers = map[string]string{}
	}
	cache := CacheNone
	if !strings.Contains(path, "/random") && (strings.HasPrefix(path, "/breed/") || strings.HasPrefix(path, "/breeds/")) {
		cache = CachePublic
	}
	r.Headers["Cache-Control"] = cache
	r.Headers["X-Content-Type-Options"] = "nosniff"
	r.Headers["Access-Control-Allow-Origin"] = "*"
	return r
}

func jsonResponse(statusCode int, body any) events.APIGatewayProxyResponse {
	resultJSON, err := json.Marshal(body)
	if err != nil {
		// Only strings, string slices and maps of them are sent, which
		// always marshal.
		panic(err)
	}
	return events.APIGatewayProxyResponse{
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(resultJSON),
		StatusCode: statusCode,
	}
}
