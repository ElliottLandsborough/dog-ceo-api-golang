// Package api answers every dog.ceo API route from one Lambda function. The
// routes, response shapes and error messages follow the Rust API, which is
// what dog.ceo runs; see the dog-ceo-api readme for the list.
package api

import (
	"context"
	"math/rand/v2"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/aws/aws-lambda-go/events"

	breed "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/breed"
	"github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/index"
	response "github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/response"
)

// Limits and messages for /breeds/list/subbreeds, as in the Rust API.
const (
	maxSubBreedsQueryBytes = 32 * 1024
	maxSubBreedsValues     = 256
	maxInvalidBreedShown   = 50
	msgQueryTooLong        = "The query string exceeds the 32768-byte limit"
	msgTooManyBreeds       = "A maximum of 256 breed values may be requested"
	msgBreedsRequired      = "Query parameter 'breeds' is required and each value must be nonempty"
	msgInvalidBreedInList  = "Breed not found (main breed does not exist or is invalid)"
	msgNoImages            = "No images available"
	msgNoBreeds            = "No breeds available"
	msgNotFound            = "Not found"
	msgMethodNotAllowed    = "Method not allowed"
	allowedMethods         = "GET, OPTIONS, HEAD"
)

// IndexSource gives the current breed index; *index.Source is the real one.
type IndexSource interface {
	Get(ctx context.Context) (*index.Index, error)
}

// Handler is the Lambda handler for API Gateway proxy requests.
type Handler struct {
	Source IndexSource
}

// Handle answers one request. It never returns an error: failures become
// JSON error responses, so API Gateway never shows its own error page.
func (h Handler) Handle(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var r events.APIGatewayProxyResponse

	switch req.HTTPMethod {
	case "OPTIONS":
		r = events.APIGatewayProxyResponse{StatusCode: 204, Headers: map[string]string{
			"Access-Control-Allow-Methods": allowedMethods,
			"Access-Control-Allow-Headers": "*",
		}}
	case "GET", "HEAD":
		r = h.route(ctx, req)
		if req.HTTPMethod == "HEAD" {
			r.Body = ""
		}
	default:
		r = response.Error(405, msgMethodNotAllowed)
		r.Headers["Allow"] = allowedMethods
	}

	return response.WithHeaders(r, req.Path), nil
}

// route matches the path to a route. Segments are compared exactly, so
// "/breeds/list/all/" (trailing slash) or "/Breeds/list" is not found, as on
// dog.ceo; only breed names are case-insensitive.
func (h Handler) route(ctx context.Context, req events.APIGatewayProxyRequest) events.APIGatewayProxyResponse {
	seg, ok := segments(req.Path)
	if !ok {
		return response.Error(404, msgNotFound)
	}

	idx, err := h.Source.Get(ctx)
	if err != nil {
		return response.FromError(err)
	}

	is := func(want ...string) bool {
		if len(seg) != len(want) {
			return false
		}
		for i, w := range want {
			if w != "*" && seg[i] != w {
				return false
			}
		}
		return true
	}

	switch {
	case is("breeds", "list", "all"):
		return response.Success(allBreeds(idx, idx.MainBreeds))
	case is("breeds", "list", "all", "random"):
		return response.Success(allBreeds(idx, sample(idx.MainBreeds, 1)))
	case is("breeds", "list", "all", "random", "*"):
		return response.Success(allBreeds(idx, sample(idx.MainBreeds, breed.ParseCount(seg[4]))))
	case is("breeds", "list"):
		return response.Success(nonNil(idx.MainBreeds))
	case is("breeds", "list", "random"):
		if len(idx.MainBreeds) == 0 {
			return response.NoData(msgNoBreeds)
		}
		return response.Success(idx.MainBreeds[rand.IntN(len(idx.MainBreeds))])
	case is("breeds", "list", "random", "*"):
		return response.Success(sample(idx.MainBreeds, breed.ParseCount(seg[3])))
	case is("breeds", "list", "subbreeds"):
		return subBreedsOf(idx, req.MultiValueQueryStringParameters)
	case is("breeds", "image", "random"):
		if len(idx.MainBreeds) == 0 {
			return response.NoData(msgNoImages)
		}
		images := idx.MainImages[idx.MainBreeds[rand.IntN(len(idx.MainBreeds))]]
		return response.Success(idx.URLs[images[rand.IntN(len(images))]])
	case is("breeds", "image", "random", "*"):
		return response.Success(sampleAcrossBreeds(idx, breed.ParseCount(seg[3])))

	// A deployed client asks for this misspelt path; dog.ceo answers it with
	// a Pembroke image rather than a 404. Matched before the sub-breed route.
	case is("breed", "corgi", "pembroke", "images", "random"):
		return randomImage(mainImages(idx, "pembroke"))

	case is("breed", "*", "list"):
		subs, err := subBreeds(idx, seg[1])
		if err != nil {
			return response.FromError(err)
		}
		return response.Success(subs)
	case is("breed", "*", "list", "random"):
		subs, err := nonEmptySubBreeds(idx, seg[1])
		if err != nil {
			return response.FromError(err)
		}
		return response.Success(subs[rand.IntN(len(subs))])
	case is("breed", "*", "list", "random", "*"):
		subs, err := nonEmptySubBreeds(idx, seg[1])
		if err != nil {
			return response.FromError(err)
		}
		return response.Success(sample(subs, breed.ParseCount(seg[4])))

	case is("breed", "*", "images"):
		return allImages(idx, mainImages(idx, seg[1]))
	case is("breed", "*", "images", "random"):
		return randomImage(mainImages(idx, seg[1]))
	case is("breed", "*", "images", "random", "*"):
		return randomImages(idx, mainImages(idx, seg[1]), seg[4])

	case is("breed", "*", "*", "images"):
		return allImages(idx, subImages(idx, seg[1], seg[2]))
	case is("breed", "*", "*", "images", "random"):
		return randomImage(subImages(idx, seg[1], seg[2]))
	case is("breed", "*", "*", "images", "random", "*"):
		return randomImages(idx, subImages(idx, seg[1], seg[2]), seg[5])
	}

	return response.Error(404, msgNotFound)
}

// segments splits "/breed/hound/images" into its decoded segments. A path
// with an empty segment ("//", a trailing slash) or bad escaping matches no
// route.
func segments(path string) ([]string, bool) {
	if !strings.HasPrefix(path, "/") || path == "/" {
		return nil, false
	}
	seg := strings.Split(path[1:], "/")
	for i, s := range seg {
		decoded, err := url.PathUnescape(s)
		if err != nil || decoded == "" {
			return nil, false
		}
		seg[i] = decoded
	}
	return seg, true
}

// imagesResult is a breed's images, or why there are none.
type imagesResult struct {
	idx    *index.Index
	images []int
	err    error
}

func mainImages(idx *index.Index, name string) imagesResult {
	main, ok := breed.NormaliseBreed(name)
	if !ok || len(idx.MainImages[main]) == 0 {
		return imagesResult{err: breed.ErrMainBreedNotFound}
	}
	return imagesResult{idx: idx, images: idx.MainImages[main]}
}

// subImages finds a sub-breed's images. An invalid main breed name is the
// main-breed 404, but a well-formed main breed that does not exist is the
// sub-breed 404, as on dog.ceo.
func subImages(idx *index.Index, mainName string, subName string) imagesResult {
	main, ok := breed.NormaliseBreed(mainName)
	if !ok {
		return imagesResult{err: breed.ErrMainBreedNotFound}
	}
	sub, ok := breed.NormaliseBreed(subName)
	if !ok || len(idx.SubImages[main][sub]) == 0 {
		return imagesResult{err: breed.ErrSubBreedNotFound}
	}
	return imagesResult{idx: idx, images: idx.SubImages[main][sub]}
}

func allImages(idx *index.Index, found imagesResult) events.APIGatewayProxyResponse {
	if found.err != nil {
		return response.FromError(found.err)
	}
	return response.Success(urls(idx, found.images))
}

func randomImage(found imagesResult) events.APIGatewayProxyResponse {
	if found.err != nil {
		return response.FromError(found.err)
	}
	return response.Success(found.idx.URLs[found.images[rand.IntN(len(found.images))]])
}

// randomImages returns up to count distinct images of one breed, capped at
// breed.MaxCount.
func randomImages(idx *index.Index, found imagesResult, count string) events.APIGatewayProxyResponse {
	if found.err != nil {
		return response.FromError(found.err)
	}
	return response.Success(urls(idx, sample(found.images, breed.ParseCount(count))))
}

func subBreeds(idx *index.Index, name string) ([]string, error) {
	main, ok := breed.NormaliseBreed(name)
	if !ok {
		return nil, breed.ErrMainBreedNotFound
	}
	subs, ok := idx.SubBreeds[main]
	if !ok {
		return nil, breed.ErrMainBreedNotFound
	}
	return subs, nil
}

func nonEmptySubBreeds(idx *index.Index, name string) ([]string, error) {
	subs, err := subBreeds(idx, name)
	if err == nil && len(subs) == 0 {
		err = breed.ErrNoSubBreeds
	}
	return subs, err
}

// allBreeds maps each of the given main breeds to its sub-breeds.
func allBreeds(idx *index.Index, mains []string) map[string][]string {
	all := make(map[string][]string, len(mains))
	for _, main := range mains {
		all[main] = idx.SubBreeds[main]
	}
	return all
}

func urls(idx *index.Index, images []int) []string {
	list := make([]string, len(images))
	for i, image := range images {
		list[i] = idx.URLs[image]
	}
	return list
}

// sample returns min(count, len(items)) distinct items in random order.
func sample[T any](items []T, count int) []T {
	count = min(count, len(items))
	picked := make([]T, len(items))
	copy(picked, items)
	for i := range count {
		j := i + rand.IntN(len(picked)-i)
		picked[i], picked[j] = picked[j], picked[i]
	}
	return picked[:count:count]
}

// sampleAcrossBreeds returns up to count distinct images (capped at
// breed.MaxCount) for /breeds/image/random/{count}. Like the Rust API, each
// pick first chooses a breed uniformly among the breeds that still have
// unpicked images, so a breed with many photos is not over-represented.
func sampleAcrossBreeds(idx *index.Index, count int) []string {
	count = min(count, breed.MaxCount, len(idx.URLs))
	take := make(map[string]int, len(idx.MainBreeds))
	open := make([]string, 0, len(idx.MainBreeds))
	for _, main := range idx.MainBreeds {
		if len(idx.MainImages[main]) > 0 {
			open = append(open, main)
		}
	}

	for picked := 0; picked < count && len(open) > 0; picked++ {
		i := rand.IntN(len(open))
		main := open[i]
		take[main]++
		if take[main] == len(idx.MainImages[main]) {
			open[i] = open[len(open)-1]
			open = open[:len(open)-1]
		}
	}

	selected := make([]string, 0, count)
	for _, main := range idx.MainBreeds {
		if n := take[main]; n > 0 {
			selected = append(selected, urls(idx, sample(idx.MainImages[main], n))...)
		}
	}
	rand.Shuffle(len(selected), func(i, j int) { selected[i], selected[j] = selected[j], selected[i] })
	return selected
}

// subBreedsOf answers /breeds/list/subbreeds?breeds=a&breeds=b with each
// requested main breed's sub-breeds. One unknown breed fails the request.
func subBreedsOf(idx *index.Index, query map[string][]string) events.APIGatewayProxyResponse {
	// API Gateway hands over the query already decoded, so its size is
	// measured re-encoded; that is the length the client sent, give or take
	// how it chose to escape.
	if len(url.Values(query).Encode()) > maxSubBreedsQueryBytes {
		return response.Error(400, msgQueryTooLong)
	}
	values := append([]string(nil), query["breeds"]...)
	if len(values) > maxSubBreedsValues {
		return response.Error(400, msgTooManyBreeds)
	}
	if len(values) == 0 {
		return response.Error(400, msgBreedsRequired)
	}
	for i, value := range values {
		values[i] = strings.TrimSpace(value)
		if values[i] == "" {
			return response.Error(400, msgBreedsRequired)
		}
	}

	found := make(map[string][]string, len(values))
	for _, value := range values {
		main, ok := breed.NormaliseBreed(value)
		subs, exists := idx.SubBreeds[main]
		if !ok || !exists {
			return response.InvalidBreed(404, msgInvalidBreedInList, showInvalidBreed(value))
		}
		found[main] = subs
	}
	return response.Success(found)
}

// showInvalidBreed percent-encodes a rejected breed value so it is safe to
// echo: only A-Z a-z 0-9 - . _ ~ and %XX escapes remain. The result is at
// most maxInvalidBreedShown bytes and is only cut between whole characters.
// Bytes that are not valid UTF-8 are encoded one at a time.
func showInvalidBreed(value string) string {
	const hex = "0123456789ABCDEF"
	var out strings.Builder

	for len(value) > 0 {
		r, size := utf8.DecodeRuneInString(value)
		if r == utf8.RuneError && size <= 1 {
			size = 1
		}
		char := value[:size]
		value = value[size:]

		needed := 0
		for i := range len(char) {
			if unreserved(char[i]) {
				needed++
			} else {
				needed += 3
			}
		}
		if out.Len()+needed > maxInvalidBreedShown {
			break
		}
		for i := range len(char) {
			if c := char[i]; unreserved(c) {
				out.WriteByte(c)
			} else {
				out.WriteByte('%')
				out.WriteByte(hex[c>>4])
				out.WriteByte(hex[c&0x0F])
			}
		}
	}

	return out.String()
}

func unreserved(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '-' || c == '.' || c == '_' || c == '~'
}

// nonNil turns a nil list into an empty one, so JSON shows [] not null.
func nonNil(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}
