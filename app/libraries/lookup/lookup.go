// Package lookup finds breeds and their images in the image bucket.
package lookup

import (
	"context"

	aws "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/aws"
	breed "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/breed"
)

// Folders lists the bucket's top-level folders, one per breed or sub-breed
// ("hound", "hound-afghan").
func Folders(ctx context.Context, svc aws.S3API, bucket string) ([]string, error) {
	folders, _, err := aws.ListObjects(ctx, svc, bucket, "/", "")
	return folders, err
}

// MainBreed checks the {breed1} path parameter: it must be letters only and
// name a breed with at least one folder. It returns the lowercased name and
// the bucket's folders.
func MainBreed(ctx context.Context, svc aws.S3API, bucket string, params map[string]string) (string, []string, error) {
	main, ok := breed.NormaliseBreed(params["breed1"])
	if !ok {
		return "", nil, breed.ErrMainBreedNotFound
	}

	folders, err := Folders(ctx, svc, bucket)
	if err != nil {
		return "", nil, err
	}

	if len(breed.BreedFolders(folders, main, "")) == 0 {
		return "", nil, breed.ErrMainBreedNotFound
	}

	return main, folders, nil
}

// BreedImages returns the image URLs for the breed in the {breed1} path
// parameter (including its sub-breeds), or for one sub-breed when {breed2}
// is set. A breed or sub-breed that does not exist, or has no images, gives
// breed.ErrMainBreedNotFound or breed.ErrSubBreedNotFound.
func BreedImages(ctx context.Context, svc aws.S3API, bucket string, cdnPrefix string, params map[string]string) ([]string, error) {
	main, folders, err := MainBreed(ctx, svc, bucket, params)
	if err != nil {
		return nil, err
	}

	notFound := breed.ErrMainBreedNotFound
	sub := ""
	if raw := params["breed2"]; raw != "" {
		notFound = breed.ErrSubBreedNotFound
		var ok bool
		if sub, ok = breed.NormaliseBreed(raw); !ok {
			return nil, notFound
		}
	}

	images := []string{}
	for _, folder := range breed.BreedFolders(folders, main, sub) {
		_, keys, err := aws.ListObjects(ctx, svc, bucket, "", folder+"/")
		if err != nil {
			return nil, err
		}
		images = append(images, keys...)
	}

	if len(images) == 0 {
		return nil, notFound
	}

	return breed.PrependStringToAllSliceStrings(images, cdnPrefix), nil
}
