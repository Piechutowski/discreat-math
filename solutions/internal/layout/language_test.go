package layout_test

import (
	"strings"
	"testing"

	"github.com/Piechutowski/discreat-math/solutions/internal/layout"
)

func TestLanguageFindKnowsPolishAndEnglish(t *testing.T) {
	for _, code := range []string{"pl", "en"} {
		if _, err := layout.LanguageFind(code); err != nil {
			t.Fatalf("language %q is not found: %v", code, err)
		}
	}
}

func TestLanguageFindRejectsUnknownCodes(t *testing.T) {
	for _, code := range []string{"", "de", "PL", "eng", "p"} {
		_, err := layout.LanguageFind(code)
		if err == nil || !strings.Contains(err.Error(), "nieznany język") {
			t.Fatalf("code %q gives %v instead of an unknown language error", code, err)
		}
	}
}
