package exercisemap

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Piechutowski/volt/assert"
)

func pageHTML(data jsonData, script string, style string) (string, error) {
	assert.That(len(data.Exercises) > 0, "the page shows exercises")
	if script == "" || style == "" {
		return "", fmt.Errorf("the compiled Elm program and the Tailwind style sheet must not be empty")
	}
	for _, part := range []string{script, style} {
		if strings.Contains(strings.ToLower(part), "</script") || strings.Contains(strings.ToLower(part), "</style") {
			return "", fmt.Errorf("the Elm program or the style sheet contains a closing script or style tag")
		}
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	page := strings.Builder{}
	page.WriteString("<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n")
	page.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	page.WriteString("<title>Discrete mathematics: exercise map</title>\n<style>\n" + style + "\n</style>\n")
	page.WriteString("</head>\n<body>\n<div id=\"app\"></div>\n")
	page.WriteString("<script type=\"application/json\" id=\"exercise-data\">")
	page.Write(encoded)
	page.WriteString("</script>\n<script>\n" + script + "\n</script>\n<script>" + pageGlue + "</script>\n")
	page.WriteString("</body>\n</html>\n")
	assert.That(!strings.Contains(string(encoded), "</"), "the encoded data cannot close its script tag")
	return page.String(), nil
}
