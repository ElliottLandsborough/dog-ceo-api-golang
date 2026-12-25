package lib

import (
	"errors"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

// MaxCount is the most images or breeds a {count} route returns.
const MaxCount = 1000

// Errors for breeds that do not exist. The response package turns them into
// the API's 404 messages.
var (
	ErrMainBreedNotFound = errors.New("Breed not found (main breed does not exist)")
	ErrSubBreedNotFound  = errors.New("Breed not found (sub breed does not exist)")
)

// NormaliseBreed lowercases a breed or sub-breed name from the URL. Names are
// letters a-z only; anything else is reported as not ok.
func NormaliseBreed(name string) (string, bool) {
	name = strings.ToLower(name)
	if name == "" {
		return "", false
	}
	for _, c := range name {
		if c < 'a' || c > 'z' {
			return "", false
		}
	}
	return name, true
}

// BreedFolders returns the image folders for a breed: for a main breed, its
// own folder and its sub-breed folders ("hound" and "hound-afghan", but not
// "houndx"); for a sub-breed, its one folder ("hound-afghan").
func BreedFolders(folders []string, main string, sub string) []string {
	matches := []string{}
	for _, folder := range folders {
		if sub != "" {
			if folder == main+"-"+sub {
				matches = append(matches, folder)
			}
		} else if folder == main || strings.HasPrefix(folder, main+"-") {
			matches = append(matches, folder)
		}
	}
	return matches
}

// ParseCount reads a {count} path segment. Only plain digits count; anything
// else (empty, zero, negative, a sign, letters, too big for an int) gives 1.
// The result is capped at MaxCount.
func ParseCount(count string) int {
	if count == "" || strings.Trim(count, "0123456789") != "" {
		return 1
	}
	i, err := strconv.Atoi(count)
	if err != nil || i < 1 {
		return 1
	}
	return min(i, MaxCount)
}

// sliceContainsString checks if a string exists in a slice of strings
func sliceContainsString(a []string, x string) bool {
	for _, n := range a {
		if x == n {
			return true
		}
	}
	return false
}

// GetRandomItemFromSliceString gets a random item from a slice of strings.
// The slice must not be empty.
func GetRandomItemFromSliceString(slice []string) string {
	// initialize global pseudo random generator
	rand.Seed(time.Now().Unix())

	// pick random string from slice
	return slice[rand.Intn(len(slice))]
}

// ListAllBreeds gets all breeds (master and sub)
func ListAllBreeds(breeds []string) map[string][]string {
	// create map of string arrays
	twoDimensionalArray := map[string][]string{}

	// loop through breeds
	for _, breed := range breeds {
		// explode by -
		exploded := strings.Split(breed, "-")

		// master breed will always be at 0
		master := exploded[0]

		_, ok := twoDimensionalArray[master]

		// master breed isn't in 2d array yet, add it
		if !ok {
			twoDimensionalArray[master] = []string{}
		}

		// sub breed exists?
		if len(exploded) > 1 {
			// sub will always be 1
			sub := exploded[1]

			// append item to slice
			twoDimensionalArray[master] = append(twoDimensionalArray[master], sub)
		}
	}

	return twoDimensionalArray
}

// ListMasterBreeds gets all master breeds
func ListMasterBreeds(breeds []string) []string {
	// slice of strings
	s := []string{}

	// loop through breeds
	for _, breed := range breeds {
		// explode by -
		exploded := strings.Split(breed, "-")

		if !sliceContainsString(s, exploded[0]) {
			// append to breeds
			s = append(s, exploded[0])
		}
	}

	return s
}

// ListSubBreeds gets all sub breeds by master breed name
func ListSubBreeds(breedFromURL string, breeds []string) []string {

	// slice of strings
	s := []string{}

	// loop through breeds
	for _, breed := range breeds {
		// explode by -
		exploded := strings.Split(breed, "-")

		// primary breed will always be there
		primary := exploded[0]

		// does the url segment match this item?
		if breedFromURL == primary {
			// sub breed exists?
			if len(exploded) > 1 {
				// sub will always be 1
				sub := exploded[1]

				// append item to slice
				s = append(s, sub)
			}
		}
	}

	return s
}

// stringSlicesAreEqual tells whether a and b contain the same elements.
// A nil argument is equivalent to an empty slice.
func stringSlicesAreEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return false
		}
	}
	return true
}

func shuffleSlice(slice []string) []string {
	// initialize global pseudo random generator
	rand.Seed(time.Now().Unix())

	// shuffle the items
	rand.Shuffle(len(slice), func(i, j int) {
		slice[i], slice[j] = slice[j], slice[i]
	})

	return slice
}

func getMultipleRandomItemsFromSliceString(slice []string, amount int) []string {
	if amount < 0 {
		amount = 0
	}

	// shuffle the items
	slice = shuffleSlice(slice)

	// dont bother if we want all the items
	if amount > len(slice) {
		return slice
	}

	// return {amount} items from slice
	return slice[0:amount]
}

// ListBreedImageRandom gets a random image from all the master breed images.
// It returns an empty slice when there are no images.
func ListBreedImageRandom(images []string) []string {
	if len(images) == 0 {
		return []string{}
	}

	// pick random image from slice
	image := GetRandomItemFromSliceString(images)

	return []string{image}
}

// ListAnyBreedMultiImageRandom gets all images from a random breed, returns {count} images
func ListAnyBreedMultiImageRandom(slice []string, count string) []string {
	return getMultipleRandomItemsFromSliceString(slice, ParseCount(count))
}

// PrependStringToAllSliceStrings prepends a string to all strings in the slice
func PrependStringToAllSliceStrings(slice []string, suffix string) []string {
	result := []string{}

	for _, s := range slice {
		result = append(result, suffix+s)
	}

	return result
}
