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

// handle answers GET /breed/{breed1}/images/random and
// /breed/{breed1}/{breed2}/images/random. An unknown breed or sub-breed gets
// a 404.
func (h handler) handle(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	images, err := lookup.BreedImages(ctx, h.svc, h.bucket, h.cdnPrefix, request.PathParameters)
	if err != nil {
		return response.FromError(err), nil
	}

	return response.ImageResponseOneDimensional(breed.ListBreedImageRandom(images)), nil
}

func main() {
	h := handler{svc: aws.S3svc(os.Getenv("BUCKET_REGION")), bucket: os.Getenv("IMAGE_BUCKET_NAME"), cdnPrefix: os.Getenv("CDN_DOMAIN_PREFIX")}
	lambda.Start(h.handle)
}
