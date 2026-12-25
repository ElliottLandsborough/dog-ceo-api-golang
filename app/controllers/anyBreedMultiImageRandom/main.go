package main

import (
	"errors"
	"fmt"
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

// handle answers GET /breeds/image/random and /breeds/image/random/{count}:
// {count} images (see breed.ParseCount) from one randomly chosen folder.
func (h handler) handle(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	folders, err := lookup.Folders(h.svc, h.bucket)
	if err != nil {
		return response.FromError(err), nil
	}
	if len(folders) == 0 {
		return response.FromError(errors.New("the image bucket has no breed folders")), nil
	}

	folder := breed.GetRandomItemFromSliceString(folders)
	_, keys, err := aws.ListObjects(h.svc, h.bucket, "", folder+"/")
	if err != nil {
		return response.FromError(err), nil
	}
	if len(keys) == 0 {
		return response.FromError(fmt.Errorf("breed folder %q has no images", folder)), nil
	}

	images := breed.PrependStringToAllSliceStrings(keys, h.cdnPrefix)
	return response.ImageResponseOneDimensional(breed.ListAnyBreedMultiImageRandom(images, request.PathParameters["count"])), nil
}

func main() {
	svc, err := aws.S3svc(os.Getenv("BUCKET_REGION"))
	if err != nil {
		log.Fatalf("creating the S3 client: %v", err)
	}

	h := handler{svc: svc, bucket: os.Getenv("IMAGE_BUCKET_NAME"), cdnPrefix: os.Getenv("CDN_DOMAIN_PREFIX")}
	lambda.Start(h.handle)
}
