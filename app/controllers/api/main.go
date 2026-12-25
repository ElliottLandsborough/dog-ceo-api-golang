// Command api is the Lambda function that serves every dog.ceo API route.
package main

import (
	"os"
	"time"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/api"
	aws "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/aws"
	"github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/index"
)

// indexTTL is how long a warm Lambda keeps its list of the bucket before
// listing it again, so new images show up within this time.
const indexTTL = 15 * time.Minute

func main() {
	source := index.NewSource(
		aws.S3svc(os.Getenv("BUCKET_REGION")),
		os.Getenv("IMAGE_BUCKET_NAME"),
		os.Getenv("CDN_DOMAIN_PREFIX"),
		indexTTL,
	)
	lambda.Start(api.Handler{Source: source}.Handle)
}
