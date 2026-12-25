package lib

import (
	"testing"

	"github.com/ElliottLandsborough/dog-ceo-api-golang/app/libraries/check"
)

func TestSliceContainsString(t *testing.T) {
	s := []string{"string1", "string2"}
	result := sliceContainsString(s, "string1")

	check.Equal(t, true, result)
}

func TestGetRandomItemFromSliceString(t *testing.T) {
	s := []string{"string1"}
	result := GetRandomItemFromSliceString(s)

	check.Equal(t, "string1", result)
}

func TestListAllBreeds(t *testing.T) {
	breeds := []string{"affenpinscher", "spaniel", "spaniel-cocker"}
	got := ListAllBreeds(breeds)
	expected := map[string][]string{
		"affenpinscher": []string{},
		"spaniel":       []string{"cocker"},
	}

	check.Equal(t, expected, got)
}

func TestListMasterBreeds(t *testing.T) {
	breeds := []string{"affenpinscher", "spaniel", "spaniel-cocker"}
	got := ListMasterBreeds(breeds)
	expected := []string{"affenpinscher", "spaniel"}

	check.Equal(t, expected, got)
}

func TestListSubBreeds(t *testing.T) {
	breeds := []string{"affenpinscher", "spaniel", "spaniel-cocker"}
	got := ListSubBreeds("spaniel", breeds)
	expected := []string{"cocker"}

	check.Equal(t, expected, got)
}

func TestStringSlicesAreEqual(t *testing.T) {
	s1 := []string{"string1", "string2", "string3", "string4", "string5"}
	s2 := []string{"string1", "string2", "string3", "string4", "string5"}
	s3 := []string{"string1"}
	s4 := []string{"1", "2", "3", "4", "5"}
	one := stringSlicesAreEqual(s1, s2)
	two := stringSlicesAreEqual(s1, s3)
	three := stringSlicesAreEqual(s1, s4)

	check.Equal(t, true, one)
	check.Equal(t, false, two)
	check.Equal(t, false, three)
}

func TestShuffleSlice(t *testing.T) {
	s := []string{"string1", "string2", "string3", "string4", "string5"}
	result := shuffleSlice(s)
	check.Equal(t, s, result)
}

func TestGetMultipleRandomItemsFromSliceString(t *testing.T) {
	s := []string{"string1", "string2", "string3", "string4", "string5"}

	result := len(getMultipleRandomItemsFromSliceString(s, 2))
	check.Equal(t, 2, result)

	result2 := len(getMultipleRandomItemsFromSliceString(s, 9999))
	check.Equal(t, 5, result2)
}

func TestListBreedImageRandom(t *testing.T) {
	images := []string{"image1.jpg"}

	check.Equal(t, images, ListBreedImageRandom(images))
	check.Equal(t, []string{}, ListBreedImageRandom([]string{}))
}

func TestListAnyBreedMultiImageRandom(t *testing.T) {
	images := []string{"image1.jpg", "image1.jpg", "image1.jpg"}
	result := ListAnyBreedMultiImageRandom(images, "2")
	expected := []string{"image1.jpg", "image1.jpg"}
	check.Equal(t, expected, result)

	// biggest 64bit integer is 9223372036854775807 (add 1 to get 9223372036854775808)
	result2 := ListAnyBreedMultiImageRandom(images, "9223372036854775808")
	check.Equal(t, 1, len(result2))

	// These used to return nothing ("0") or panic ("-5").
	for _, count := range []string{"0", "-5", "+2", "abc", ""} {
		check.Equal(t, 1, len(ListAnyBreedMultiImageRandom(images, count)), count)
	}
}

func TestGetMultipleRandomItemsFromSliceStringNegative(t *testing.T) {
	s := []string{"string1", "string2"}
	check.Equal(t, 0, len(getMultipleRandomItemsFromSliceString(s, -1)))
}

func TestNormaliseBreed(t *testing.T) {
	for in, want := range map[string]string{"hound": "hound", "HOUND": "hound", "Hound": "hound"} {
		got, ok := NormaliseBreed(in)
		check.True(t, ok, in)
		check.Equal(t, want, got, in)
	}
	for _, in := range []string{"", "hound1", "hound-afghan", "hound/afghan", "../x", "h ound", "hünd"} {
		_, ok := NormaliseBreed(in)
		check.False(t, ok, in)
	}
}

func TestBreedFolders(t *testing.T) {
	folders := []string{"affenpinscher", "hound", "hound-afghan", "hound-basset", "houndx"}

	check.Equal(t, []string{"hound", "hound-afghan", "hound-basset"}, BreedFolders(folders, "hound", ""))
	check.Equal(t, []string{"hound-afghan"}, BreedFolders(folders, "hound", "afghan"))
	check.Equal(t, []string{}, BreedFolders(folders, "h", ""))
	check.Equal(t, []string{}, BreedFolders(folders, "hound", "nope"))
	check.Equal(t, []string{"houndx"}, BreedFolders(folders, "houndx", ""))
}

func TestParseCount(t *testing.T) {
	cases := map[string]int{
		"1": 1, "3": 3, "0003": 3, "1000": 1000, "1001": 1000, "999999999999999999999999": 1,
		"": 1, "0": 1, "-5": 1, "+5": 1, "abc": 1, "5abc": 1, " 5": 1,
	}
	for in, want := range cases {
		check.Equal(t, want, ParseCount(in), in)
	}
}

func TestPrependStringToAllSliceStrings(t *testing.T) {
	images := []string{"image1.jpg", "image2.jpg"}
	prefix := "http://website.com"
	expected := []string{prefix + "image1.jpg", prefix + "image2.jpg"}
	got := PrependStringToAllSliceStrings(images, prefix)

	check.Equal(t, expected, got)
}
