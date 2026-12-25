package main

import (
	"log"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go/service/s3/s3iface"

	aws "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/aws"
	breed "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/breed"
	lookup "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/lookup"
	response "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/response"
)

// handler answers requests using an S3 client made once, when the Lambda starts.
type handler struct {
	svc       s3iface.S3API
	bucket    string
	cdnPrefix string
}

// handle answers GET /breed/{breed1}/images/random and
// /breed/{breed1}/{breed2}/images/random. An unknown breed or sub-breed gets
// a 404.
func (h handler) handle(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	images, err := lookup.BreedImages(h.svc, h.bucket, h.cdnPrefix, request.PathParameters)
	if err != nil {
		return response.FromError(err), nil
	}

	return response.ImageResponseOneDimensional(breed.ListBreedImageRandom(images)), nil
}

func main() {
	svc, err := aws.S3svc(os.Getenv("BUCKET_REGION"))
	if err != nil {
		log.Fatalf("creating the S3 client: %v", err)
	}

	h := handler{svc: svc, bucket: os.Getenv("IMAGE_BUCKET_NAME"), cdnPrefix: os.Getenv("CDN_DOMAIN_PREFIX")}
	lambda.Start(h.handle)
}
