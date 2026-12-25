package main

import (
	"context"
	"errors"
	"fmt"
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

// handle answers GET /breeds/image/random and /breeds/image/random/{count}:
// {count} images (see breed.ParseCount) from one randomly chosen folder.
func (h handler) handle(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	folders, err := lookup.Folders(ctx, h.svc, h.bucket)
	if err != nil {
		return response.FromError(err), nil
	}
	if len(folders) == 0 {
		return response.FromError(errors.New("the image bucket has no breed folders")), nil
	}

	folder := breed.GetRandomItemFromSliceString(folders)
	_, keys, err := aws.ListObjects(ctx, h.svc, h.bucket, "", folder+"/")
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
	h := handler{svc: aws.S3svc(os.Getenv("BUCKET_REGION")), bucket: os.Getenv("IMAGE_BUCKET_NAME"), cdnPrefix: os.Getenv("CDN_DOMAIN_PREFIX")}
	lambda.Start(h.handle)
}
