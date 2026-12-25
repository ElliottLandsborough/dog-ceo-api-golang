package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/aws/aws-lambda-go/events"

	"github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/aws/awstest"
	"github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/check"
	"github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/index"
)

const cdn = "https://images.dog.ceo/breeds/"

var testKeys = []string{
	"beagle/be1.jpg",
	"beagle/be2.jpg",
	"beagle/be3.jpg",
	"hound-afghan/af1.jpg",
	"hound-afghan/af2.jpg",
	"hound-basset/ba1.jpg",
	"pembroke/pe1.jpg",
}

// fixed is an IndexSource that always returns the same index or error.
type fixed struct {
	idx *index.Index
	err error
}

func (f fixed) Get(context.Context) (*index.Index, error) { return f.idx, f.err }

func testHandler() Handler {
	return Handler{Source: fixed{idx: index.Build(testKeys, cdn)}}
}

func get(t *testing.T, h Handler, path string) events.APIGatewayProxyResponse {
	t.Helper()
	return do(t, h, events.APIGatewayProxyRequest{HTTPMethod: "GET", Path: path})
}

func do(t *testing.T, h Handler, req events.APIGatewayProxyRequest) events.APIGatewayProxyResponse {
	t.Helper()
	r, err := h.Handle(context.Background(), req)
	if err != nil {
		t.Fatalf("%s %s returned an error: %v", req.HTTPMethod, req.Path, err)
	}
	return r
}

// body is a decoded success response.
type body struct {
	Status  string          `json:"status"`
	Message json.RawMessage `json:"message"`
}

func decode[T any](t *testing.T, r events.APIGatewayProxyResponse) T {
	t.Helper()
	var b body
	if err := json.Unmarshal([]byte(r.Body), &b); err != nil {
		t.Fatalf("bad JSON %q: %v", r.Body, err)
	}
	check.Equal(t, "success", b.Status, r.Body)
	var message T
	if err := json.Unmarshal(b.Message, &message); err != nil {
		t.Fatalf("unexpected message in %q: %v", r.Body, err)
	}
	return message
}

func img(path string) string { return cdn + path }

func TestFixedResponses(t *testing.T) {
	cases := map[string]string{
		"/breeds/list/all":           `{"message":{"beagle":[],"hound":["afghan","basset"],"pembroke":[]},"status":"success"}`,
		"/breeds/list":               `{"message":["beagle","hound","pembroke"],"status":"success"}`,
		"/breed/hound/list":          `{"message":["afghan","basset"],"status":"success"}`,
		"/breed/HOUND/list":          `{"message":["afghan","basset"],"status":"success"}`,
		"/breed/beagle/list":         `{"message":[],"status":"success"}`,
		"/breed/hound/images":        `{"message":["` + img("hound-afghan/af1.jpg") + `","` + img("hound-afghan/af2.jpg") + `","` + img("hound-basset/ba1.jpg") + `"],"status":"success"}`,
		"/breed/hound/afghan/images": `{"message":["` + img("hound-afghan/af1.jpg") + `","` + img("hound-afghan/af2.jpg") + `"],"status":"success"}`,
		"/breed/Hound/AFGHAN/images": `{"message":["` + img("hound-afghan/af1.jpg") + `","` + img("hound-afghan/af2.jpg") + `"],"status":"success"}`,
	}

	for path, want := range cases {
		r := get(t, testHandler(), path)
		check.Equal(t, 200, r.StatusCode, path)
		check.Equal(t, want, r.Body, path)
	}
}

func TestSingleRandomItemsAreStrings(t *testing.T) {
	h := testHandler()
	for path, allowed := range map[string][]string{
		"/breeds/list/random":                 {"beagle", "hound", "pembroke"},
		"/breed/hound/list/random":            {"afghan", "basset"},
		"/breed/beagle/images/random":         {img("beagle/be1.jpg"), img("beagle/be2.jpg"), img("beagle/be3.jpg")},
		"/breed/hound/basset/images/random":   {img("hound-basset/ba1.jpg")},
		"/breed/corgi/pembroke/images/random": {img("pembroke/pe1.jpg")},
		"/breeds/image/random":                {img("beagle/be1.jpg"), img("beagle/be2.jpg"), img("beagle/be3.jpg"), img("hound-afghan/af1.jpg"), img("hound-afghan/af2.jpg"), img("hound-basset/ba1.jpg"), img("pembroke/pe1.jpg")},
	} {
		got := decode[string](t, get(t, h, path))
		check.True(t, slices.Contains(allowed, got), path+" gave "+got)
	}

	all := decode[map[string][]string](t, get(t, h, "/breeds/list/all/random"))
	check.Equal(t, 1, len(all), "/breeds/list/all/random gives one breed")
}

func TestRandomCounts(t *testing.T) {
	h := testHandler()
	cases := []struct {
		path string
		want int
	}{
		{"/breeds/list/random/2", 2},
		{"/breeds/list/random/50", 3},
		{"/breeds/list/random/0", 1},
		{"/breeds/list/random/abc", 1},
		{"/breed/hound/list/random/5", 2},
		{"/breed/beagle/images/random/2", 2},
		{"/breed/beagle/images/random/99", 3},
		{"/breed/hound/afghan/images/random/9", 2},
		{"/breeds/image/random/3", 3},
		{"/breeds/image/random/1000", len(testKeys)},
		{"/breeds/image/random/abc", 1},
	}
	for _, c := range cases {
		got := decode[[]string](t, get(t, h, c.path))
		check.Equal(t, c.want, len(got), c.path)
		sorted := slices.Clone(got)
		slices.Sort(sorted)
		check.Equal(t, len(got), len(slices.Compact(sorted)), c.path+" has no repeats")
	}

	all := decode[map[string][]string](t, get(t, h, "/breeds/list/all/random/2"))
	check.Equal(t, 2, len(all))
	for main, subs := range all {
		check.Equal(t, index.Build(testKeys, cdn).SubBreeds[main], subs)
	}
}

func TestRandomImagesAcrossBreedsAreSpread(t *testing.T) {
	// One breed has 300 images and another has 1. Each pick chooses a breed
	// first, so the one-image breed should come up about half the time, not
	// once in 301.
	keys := []string{"rare/r.jpg"}
	for i := range 300 {
		keys = append(keys, fmt.Sprintf("common/c%d.jpg", i))
	}
	h := Handler{Source: fixed{idx: index.Build(keys, cdn)}}

	rare := 0
	for range 400 {
		got := decode[[]string](t, get(t, h, "/breeds/image/random/1"))
		if got[0] == img("rare/r.jpg") {
			rare++
		}
	}
	// Expect about 200; below 100 would need about 20 standard deviations.
	check.True(t, rare > 100, fmt.Sprintf("the one-image breed came up %d times in 400", rare))

	both := decode[[]string](t, get(t, h, "/breeds/image/random/301"))
	check.Equal(t, 301, len(both), "asking for every image returns every image")
}

func TestNotFound(t *testing.T) {
	const (
		notFound = `{"status":"error","message":"Not found","code":404}`
		mainErr  = `{"status":"error","message":"Breed not found (main breed does not exist)","code":404}`
		subErr   = `{"status":"error","message":"Breed not found (sub breed does not exist)","code":404}`
		noSubs   = `{"status":"error","message":"Breed not found (no sub breeds exist for this main breed)","code":404}`
	)
	cases := map[string]string{
		"/":                           notFound,
		"":                            notFound,
		"/nope":                       notFound,
		"/breeds/list/all/":           notFound,
		"/Breeds/list":                notFound,
		"/breed//images":              notFound,
		"/breed/hound/info":           notFound,
		"/breed/%zz/images":           notFound,
		"/breed/nope/images":          mainErr,
		"/breed/nope/images/random":   mainErr,
		"/breed/nope/images/random/3": mainErr,
		"/breed/nope/list":            mainErr,
		"/breed/nope/list/random":     mainErr,
		"/breed/hound1/images":        mainErr,
		"/breed/hound1/list":          mainErr,
		"/breed/" + strings.Repeat("a", 65) + "/images": mainErr,
		"/breed/hound/nope/images":                      subErr,
		"/breed/hound/nope/images/random":               subErr,
		"/breed/hound/nope/images/random/2":             subErr,
		"/breed/nope/afghan/images":                     subErr,
		"/breed/nope/afghan/images/random":              subErr,
		"/breed/hound1/afghan/images":                   mainErr,
		"/breed/hound/afghan1/images":                   subErr,
		"/breed/beagle/list/random":                     noSubs,
		"/breed/beagle/list/random/3":                   noSubs,
	}
	for path, want := range cases {
		r := get(t, testHandler(), path)
		check.Equal(t, 404, r.StatusCode, path)
		check.Equal(t, want, r.Body, path)
	}
}

func TestSubBreedsOf(t *testing.T) {
	h := testHandler()
	query := func(values ...string) events.APIGatewayProxyRequest {
		return events.APIGatewayProxyRequest{
			HTTPMethod:                      "GET",
			Path:                            "/breeds/list/subbreeds",
			MultiValueQueryStringParameters: map[string][]string{"breeds": values},
		}
	}

	r := do(t, h, query("HOUND", "  beagle\t"))
	check.Equal(t, 200, r.StatusCode)
	check.Equal(t, `{"message":{"beagle":[],"hound":["afghan","basset"]},"status":"success"}`, r.Body)

	required := `{"status":"error","message":"Query parameter 'breeds' is required and each value must be nonempty","code":400}`
	for _, req := range []events.APIGatewayProxyRequest{
		{HTTPMethod: "GET", Path: "/breeds/list/subbreeds"},
		query(" "),
		query("hound", ""),
	} {
		r = do(t, h, req)
		check.Equal(t, 400, r.StatusCode)
		check.Equal(t, required, r.Body)
	}

	r = do(t, h, query("hound", "bull dog"))
	check.Equal(t, 404, r.StatusCode)
	check.Equal(t, `{"status":"error","message":"Breed not found (main breed does not exist or is invalid)","code":404,"invalid_breed":"bull%20dog"}`, r.Body)

	r = do(t, h, query("NOTABREED"))
	check.Contains(t, r.Body, `"invalid_breed":"NOTABREED"`)

	many := make([]string, 257)
	for i := range many {
		many[i] = "hound"
	}
	r = do(t, h, query(many...))
	check.Equal(t, 400, r.StatusCode)
	check.Contains(t, r.Body, "A maximum of 256 breed values may be requested")
	check.Equal(t, 200, do(t, h, query(many[:256]...)).StatusCode, "256 values are allowed")

	r = do(t, h, query(strings.Repeat("a", 33000)))
	check.Equal(t, 400, r.StatusCode)
	check.Contains(t, r.Body, "The query string exceeds the 32768-byte limit")

	values := []string{" hound "}
	do(t, h, query(values...))
	check.Equal(t, " hound ", values[0], "the request's values are not changed")
}

func TestShowInvalidBreed(t *testing.T) {
	cases := map[string]string{
		"notadog":                     "notadog",
		"bull dog":                    "bull%20dog",
		"bull&dog":                    "bull%26dog",
		"<script>":                    "%3Cscript%3E",
		"a\r\nb":                      "a%0D%0Ab",
		"\x00":                        "%00",
		"🐶":                           "%F0%9F%90%B6",
		"\xff\xfe\xfd":                "%FF%FE%FD",
		"ab\xffcd":                    "ab%FFcd",
		strings.Repeat("a", 60):       strings.Repeat("a", 50),
		strings.Repeat("a", 48) + " ": strings.Repeat("a", 48),
	}
	for in, want := range cases {
		check.Equal(t, want, showInvalidBreed(in), in)
	}

	shown := showInvalidBreed(strings.Repeat("💥", 100))
	check.Equal(t, 48, len(shown), "four whole emoji, never part of one")
}

func TestHeaders(t *testing.T) {
	h := testHandler()
	r := get(t, h, "/breeds/list/all")
	check.Equal(t, "application/json", r.Headers["Content-Type"])
	check.Equal(t, "public, max-age=300, s-maxage=600, stale-while-revalidate=30", r.Headers["Cache-Control"])
	check.Equal(t, "nosniff", r.Headers["X-Content-Type-Options"])
	check.Equal(t, "*", r.Headers["Access-Control-Allow-Origin"])

	check.Equal(t, "no-store", get(t, h, "/breeds/image/random").Headers["Cache-Control"])
	check.Equal(t, "public, max-age=300, s-maxage=600, stale-while-revalidate=30", get(t, h, "/breed/nope/images").Headers["Cache-Control"], "breed errors are cached like dog.ceo")
	check.Equal(t, "no-store", get(t, h, "/nope").Headers["Cache-Control"])
}

func TestMethods(t *testing.T) {
	h := testHandler()

	r := do(t, h, events.APIGatewayProxyRequest{HTTPMethod: "HEAD", Path: "/breeds/list"})
	check.Equal(t, 200, r.StatusCode)
	check.Equal(t, "", r.Body)

	r = do(t, h, events.APIGatewayProxyRequest{HTTPMethod: "OPTIONS", Path: "/breeds/list"})
	check.Equal(t, 204, r.StatusCode)
	check.Equal(t, "GET, OPTIONS, HEAD", r.Headers["Access-Control-Allow-Methods"])
	check.Equal(t, "*", r.Headers["Access-Control-Allow-Origin"])

	for _, method := range []string{"POST", "PUT", "DELETE", ""} {
		r = do(t, h, events.APIGatewayProxyRequest{HTTPMethod: method, Path: "/breeds/list"})
		check.Equal(t, 405, r.StatusCode, method)
		check.Equal(t, `{"status":"error","message":"Method not allowed","code":405}`, r.Body, method)
		check.Equal(t, "GET, OPTIONS, HEAD", r.Headers["Allow"], method)
	}
}

func TestEmptyBucket(t *testing.T) {
	h := Handler{Source: fixed{idx: index.Build(nil, cdn)}}

	for path, want := range map[string]string{
		"/breeds/image/random": `{"message":"No images available","status":"error"}`,
		"/breeds/list/random":  `{"message":"No breeds available","status":"error"}`,
	} {
		r := get(t, h, path)
		check.Equal(t, 500, r.StatusCode, path)
		check.Equal(t, want, r.Body, path)
	}

	for path, want := range map[string]string{
		"/breeds/list/all":          `{"message":{},"status":"success"}`,
		"/breeds/list/all/random":   `{"message":{},"status":"success"}`,
		"/breeds/list/all/random/3": `{"message":{},"status":"success"}`,
		"/breeds/list":              `{"message":[],"status":"success"}`,
		"/breeds/list/random/3":     `{"message":[],"status":"success"}`,
		"/breeds/image/random/3":    `{"message":[],"status":"success"}`,
	} {
		r := get(t, h, path)
		check.Equal(t, 200, r.StatusCode, path)
		check.Equal(t, want, r.Body, path)
	}

	check.Equal(t, 404, get(t, h, "/breed/corgi/pembroke/images/random").StatusCode)
}

func TestIndexFailure(t *testing.T) {
	h := Handler{Source: fixed{err: errors.New("access denied to secret-bucket")}}

	r := get(t, h, "/breeds/list")
	check.Equal(t, 500, r.StatusCode)
	check.Equal(t, `{"status":"error","message":"Internal server error","code":500}`, r.Body)
	check.NotContains(t, r.Body, "secret-bucket")
}

func TestWithRealSource(t *testing.T) {
	bucket := awstest.DogBucket()
	h := Handler{Source: index.NewSource(bucket, "bucket", cdn, 0)}

	r := get(t, h, "/breed/hound/list")
	check.Equal(t, `{"message":["afghan","basset"],"status":"success"}`, r.Body)
}
