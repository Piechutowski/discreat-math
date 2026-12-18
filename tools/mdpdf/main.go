// Command mdpdf renders the course Markdown notes to PDF.
//
// Pipeline: Markdown (Obsidian embeds) -> pandoc (HTML5 + MathML, resources
// embedded) -> headless Chromium print-to-PDF.
//
// Usage:
//
//	go run ./tools/mdpdf -out 2026/pdf_en 2026/markdown_archive/05__lec__relations.md ...
package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed style.css
var styleCSS string

// TeX Gyre DejaVu Math (DejaVu/Bitstream Vera licence, see
// fonts/LICENSE-texgyredejavu-math.txt): a sans-serif font
// with an OpenType MATH table, which Chromium needs to lay out MathML well
// (stretchy brackets, matrices, aligned equations).
//
//go:embed fonts/texgyredejavu-math.otf
var mathFont []byte

var (
	embedRe  = regexp.MustCompile(`!\[\[([^\]|]+?)(?:\|(\d+))?\]\]`)
	polishRe = regexp.MustCompile(`\(\*([^*\n]+?)\*`)
	titleRe  = regexp.MustCompile(`(?m)^# (.+)$`)
)

func main() {
	out := flag.String("out", "pdf_en", "output directory for PDFs")
	chrome := flag.String("chrome", "/opt/pw-browsers/chromium-1243/chrome-linux64/chrome", "Chromium binary")
	header := flag.String("header", "Discrete Mathematics (dr Popieluch)", "running page header")
	keepHTML := flag.Bool("keep-html", false, "keep the intermediate HTML next to the PDF")
	flag.Parse()
	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: mdpdf -out DIR file.md ...")
		os.Exit(2)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fail(err)
	}
	tmp, err := os.MkdirTemp("", "mdpdf-")
	if err != nil {
		fail(err)
	}
	defer os.RemoveAll(tmp)

	css := strings.ReplaceAll(styleCSS, "{{HEADER}}", cssString(*header))
	cssPath := filepath.Join(tmp, "style.css")
	if err := os.WriteFile(cssPath, []byte(css), 0o644); err != nil {
		fail(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "texgyredejavu-math.otf"), mathFont, 0o644); err != nil {
		fail(err)
	}

	for _, in := range flag.Args() {
		if err := render(in, *out, tmp, cssPath, *chrome, *keepHTML); err != nil {
			fail(fmt.Errorf("%s: %w", in, err))
		}
	}
}

func render(in, outDir, tmp, cssPath, chrome string, keepHTML bool) error {
	src, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	absDir, err := filepath.Abs(filepath.Dir(in))
	if err != nil {
		return err
	}
	md := preprocess(string(src), filepath.Join(absDir, "drawings"))

	title := strings.TrimSuffix(filepath.Base(in), ".md")
	if m := titleRe.FindStringSubmatch(md); m != nil {
		title = strings.NewReplacer("*", "", "$", "").Replace(m[1])
	}

	base := strings.TrimSuffix(filepath.Base(in), ".md")
	mdPath := filepath.Join(tmp, base+".md")
	htmlPath := filepath.Join(tmp, base+".html")
	if err := os.WriteFile(mdPath, []byte(md), 0o644); err != nil {
		return err
	}

	pandoc := exec.Command("pandoc", mdPath,
		"-f", "markdown+tex_math_dollars+raw_html-implicit_figures",
		"-t", "html5", "--standalone", "--mathml", "--embed-resources",
		"--css", cssPath,
		"--resource-path", absDir,
		"--metadata", "pagetitle="+title,
		"--metadata", "lang=en",
		"-o", htmlPath)
	if err := run(pandoc); err != nil {
		return fmt.Errorf("pandoc: %w", err)
	}

	outAbs, err := filepath.Abs(filepath.Join(outDir, base+".pdf"))
	if err != nil {
		return err
	}
	cr := exec.Command(chrome, "--headless", "--no-sandbox", "--disable-gpu",
		"--no-pdf-header-footer", "--force-color-profile=srgb",
		"--print-to-pdf="+outAbs, "file://"+htmlPath)
	if err := run(cr); err != nil {
		return fmt.Errorf("chromium: %w", err)
	}
	if keepHTML {
		h, _ := os.ReadFile(htmlPath)
		_ = os.WriteFile(strings.TrimSuffix(outAbs, ".pdf")+".html", h, 0o644)
	}
	fmt.Println("wrote", outAbs)
	return nil
}

// preprocess turns Obsidian embeds into standard Markdown images and marks
// Polish terms written as "(*termin*" so the stylesheet can colour them.
func preprocess(md, drawings string) string {
	md = embedRe.ReplaceAllStringFunc(md, func(s string) string {
		m := embedRe.FindStringSubmatch(s)
		img := fmt.Sprintf("![](%s)", filepath.Join(drawings, m[1]))
		if m[2] != "" {
			img += fmt.Sprintf("{width=%spx}", m[2])
		}
		return `<div class="figure">` + "\n\n" + img + "\n\n" + `</div>`
	})
	var b bytes.Buffer
	for _, line := range strings.SplitAfter(md, "\n") {
		// Leave display math and code untouched.
		if strings.HasPrefix(strings.TrimSpace(line), "$$") || strings.HasPrefix(line, "    ") {
			b.WriteString(line)
			continue
		}
		b.WriteString(polishRe.ReplaceAllString(line, `(<span class="pl">$1</span>`))
	}
	return b.String()
}

func cssString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

func run(c *exec.Cmd) error {
	var stderr bytes.Buffer
	c.Stderr = &stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("%v: %s", err, stderr.String())
	}
	return nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "mdpdf:", err)
	os.Exit(1)
}
