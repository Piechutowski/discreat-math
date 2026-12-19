package pdfobject_test

import (
	"bytes"
	"testing"

	"github.com/Piechutowski/discreat-math/solutions/internal/pdfobject"
)

var objectSamples = []string{
	"<< /Name (lit\\(eral\\) \\101 \\n) /Hex <48656C6C6F> /Array [1 -2.5 .5 true false null /A#20B 3 0 R] " +
		"/Nested << /K [<< >> []] >> >>",
	"[ 12 0 R 7 8 /N 0 ]",
	"(nested (parentheses) stay) % a comment",
	"/Name#2Fwith#23escapes",
	"[1 2 [3 [4 [5]]]]",
}

func roundTrip(t *testing.T, data []byte) {
	t.Helper()
	object, _, err := pdfobject.Parse(data, 0)
	if err != nil {
		return
	}
	if _, stream := object.(pdfobject.Stream); stream {
		return
	}
	first := pdfobject.Append(nil, object)
	again, _, err := pdfobject.Parse(first, 0)
	if err != nil {
		t.Fatalf("the written form %q of %q does not parse: %v", first, data, err)
	}
	if second := pdfobject.Append(nil, again); !bytes.Equal(first, second) {
		t.Fatalf("%q writes as %q and then as %q", data, first, second)
	}
}

func TestEverySampleParsesAndSurvivesARoundTrip(t *testing.T) {
	for _, sample := range objectSamples {
		if _, _, err := pdfobject.Parse([]byte(sample), 0); err != nil {
			t.Fatalf("%q does not parse: %v", sample, err)
		}
		roundTrip(t, []byte(sample))
	}
}

func TestLiteralStringsKeepTheirBytes(t *testing.T) {
	object, end, err := pdfobject.Parse([]byte("(a\\)b\\\\c\\101\\\nd) rest"), 0)
	if err != nil {
		t.Fatalf("the string does not parse: %v", err)
	}
	text, ok := object.(pdfobject.String)
	if !ok || string(text.Bytes) != "a)b\\cAd" {
		t.Fatalf("the string parses as %#v", object)
	}
	if end != len("(a\\)b\\\\c\\101\\\nd)") {
		t.Fatalf("the parse ends at %d", end)
	}
}

func TestReferencesNeedTwoNumbersAndR(t *testing.T) {
	object, _, err := pdfobject.Parse([]byte("[3 0 R 4 5]"), 0)
	if err != nil {
		t.Fatalf("the array does not parse: %v", err)
	}
	array := object.(pdfobject.Array)
	if len(array) != 3 || array[0] != (pdfobject.Reference{Number: 3, Generation: 0}) {
		t.Fatalf("the array parses as %#v", array)
	}
}

func FuzzParse(f *testing.F) {
	for _, sample := range objectSamples {
		f.Add([]byte(sample))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		roundTrip(t, data)
	})
}
