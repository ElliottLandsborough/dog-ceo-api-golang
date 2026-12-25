package main

import (
	"context"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	aws "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/aws"
	breed "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/breed"
	lookup "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/lookup"
	response "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/response"
)

// handler answers requests using an S3 client made once, when the Lambda starts.
type handler struct {
	svc       aws.S3API
	bucket    string
	cdnPrefix string
}

// handle answers GET /breeds/list/all.
func (h handler) handle(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	folders, err := lookup.Folders(ctx, h.svc, h.bucket)
	if err != nil {
		return response.FromError(err), nil
	}

	return response.BreedResponseTwoDimensional(breed.ListAllBreeds(folders)), nil
}

func main() {
	h := handler{svc: aws.S3svc(os.Getenv("BUCKET_REGION")), bucket: os.Getenv("IMAGE_BUCKET_NAME"), cdnPrefix: os.Getenv("CDN_DOMAIN_PREFIX")}
	lambda.Start(h.handle)
}
