package content_test

import (
	"bytes"
	"testing"

	"github.com/Piechutowski/discreat-math/solutions/internal/content"
)

var streamSamples = []string{
	"q 1 0 0 1 0 0 cm BT /F1 12 Tf [(a) -20 <0041>] TJ ET Q",
	"BI /W 2 /H 1 /BPC 8 /CS /G ID \x00\xff EI 0 0 m 10 10 l S",
	"/Span << /ActualText <FEFF0105> >> BDC (x) Tj EMC 1 0 0 rg 0.5 g",
	"1 2 (three) \" T* (four) '",
}

func roundTrip(t *testing.T, data []byte) {
	t.Helper()
	operations, err := content.Parse(data)
	if err != nil {
		return
	}
	first := content.Append(nil, operations)
	again, err := content.Parse(first)
	if err != nil {
		t.Fatalf("the written form %q of %q does not parse: %v", first, data, err)
	}
	if second := content.Append(nil, again); !bytes.Equal(first, second) {
		t.Fatalf("%q writes as %q and then as %q", data, first, second)
	}
}

func TestEverySampleParsesAndSurvivesARoundTrip(t *testing.T) {
	for _, sample := range streamSamples {
		if _, err := content.Parse([]byte(sample)); err != nil {
			t.Fatalf("%q does not parse: %v", sample, err)
		}
		roundTrip(t, []byte(sample))
	}
}

func TestOperationsCarryTheirOperandsAndInlineImagesTheirData(t *testing.T) {
	operations, err := content.Parse([]byte(streamSamples[1]))
	if err != nil {
		t.Fatalf("the sample does not parse: %v", err)
	}
	operators := []string{}
	for _, operation := range operations {
		operators = append(operators, operation.Operator)
	}
	if len(operations) != 4 || operations[0].Operator != "BI" || !bytes.Equal(operations[0].Data, []byte{0, 0xff}) {
		t.Fatalf("the sample parses as %v with image data %q", operators, operations[0].Data)
	}
	if len(operations[1].Operands) != 2 || operations[3].Operator != "S" {
		t.Fatalf("the path operations are %v", operators)
	}
}

func FuzzParse(f *testing.F) {
	for _, sample := range streamSamples {
		f.Add([]byte(sample))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		roundTrip(t, data)
	})
}
