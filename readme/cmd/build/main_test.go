package main

import (
	"encoding/json"
	"encoding/xml"
	"html"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func loadTestFixtures(t *testing.T) (FontSet, Content) {
	t.Helper()
	root := filepath.Join("..", "..")
	gb, err := os.ReadFile(filepath.Join(root, "glyphs.json"))
	if err != nil {
		t.Fatalf("read glyphs.json: %v", err)
	}
	var fonts FontSet
	if err := json.Unmarshal(gb, &fonts); err != nil {
		t.Fatalf("unmarshal glyphs.json: %v", err)
	}
	cb, err := os.ReadFile(filepath.Join(root, "content.json"))
	if err != nil {
		t.Fatalf("read content.json: %v", err)
	}
	var content Content
	if err := json.Unmarshal(cb, &content); err != nil {
		t.Fatalf("unmarshal content.json: %v", err)
	}
	return fonts, content
}

func hexLuminance(t *testing.T, hex string) float64 {
	t.Helper()
	if len(hex) != 7 || hex[0] != '#' {
		t.Fatalf("invalid hex color %q", hex)
	}
	parseCh := func(s string) float64 {
		v, err := strconv.ParseUint(s, 16, 8)
		if err != nil {
			t.Fatalf("parse hex %q: %v", hex, err)
		}
		c := float64(v) / 255.0
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	r := parseCh(hex[1:3])
	g := parseCh(hex[3:5])
	b := parseCh(hex[5:7])
	return 0.2126*r + 0.7152*g + 0.0722*b
}

func contrastRatio(t *testing.T, a, b string) float64 {
	t.Helper()
	l1 := hexLuminance(t, a)
	l2 := hexLuminance(t, b)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func TestWCAGAAContrastAndKnownSocialIDs(t *testing.T) {
	_, c := loadTestFixtures(t)
	for _, s := range c.Socials {
		if !knownSocialIDs[s.ID] {
			t.Errorf("unknown social ID %q", s.ID)
		}
	}
	for _, th := range []Theme{DarkTheme, LightTheme} {
		for _, bg := range []struct {
			name, color string
		}{
			{"Surface", th.Surface},
			{"BadgeBg", th.BadgeBg},
		} {
			for _, fg := range []struct {
				name, color string
			}{
				{"Ink", th.Ink},
				{"Secondary", th.Secondary},
				{"Muted", th.Muted},
				{"AccentText", th.AccentText},
			} {
				ratio := contrastRatio(t, fg.color, bg.color)
				if ratio < 4.5 {
					t.Errorf("theme %s %s (%s) on %s (%s) contrast %.2f < 4.50", th.Name, fg.name, fg.color, bg.name, bg.color, ratio)
				}
			}
		}
	}
}

func TestNoMissingGlyphs(t *testing.T) {
	fonts, c := loadTestFixtures(t)
	check := func(fontName, text string) {
		fd, ok := fonts[fontName]
		if !ok {
			t.Fatalf("missing font %q", fontName)
		}
		for _, r := range text {
			if _, exists := fd.Glyphs[string(r)]; !exists {
				t.Errorf("missing glyph %q in font %s for %q", string(r), fontName, text)
			}
		}
	}
	check("display", c.Brand.Name)
	check("mono", c.Brand.StudioLabel+"  ·  "+c.Brand.Location)
	for _, ln := range c.Brand.LeadLines {
		check("sans", ln)
	}
	check("mono", c.Brand.Disciplines)
	check("mono", c.Brand.URLDisplay)
	check("mono", c.Brand.FooterNote)
	check("mono", footerTextRight(c))
	check("display", "Studio & Focus")
	check("mono", "DISCIPLINES")
	check("display", c.Featured.Title)
	check("sans", c.Featured.Desc)
	check("mono", c.Featured.Kicker+"  ·  "+c.Featured.Status)
	check("mono", c.Featured.URLDisplay)
	check("mono", c.Featured.Stack)
	check("mono", c.Featured.Badge)
	for _, item := range c.Focus {
		check("mono", item.Kicker)
		check("mono", item.Badge)
		check("display", item.Title)
		for _, ln := range item.DescLines {
			check("sans", ln)
		}
		check("mono", item.Stack)
	}
	check("display", "Principles")
	check("mono", "INVARIANTS")
	for _, p := range c.Principles {
		check("sansMed", p.Name)
		check("sans", p.Desc)
	}
	check("display", "Stack")
	check("mono", "TOOLS & LANGUAGES")
	for _, s := range c.Stack {
		check("mono", strings.ToUpper(s.Group))
		check("sans", s.Items)
	}
	check("display", "Links")
	check("mono", "OFFICIAL CHANNELS")
	for _, s := range c.Socials {
		check("mono", s.Kicker)
		check("display", s.Label)
		check("mono", s.Handle)
	}
}

func TestLayoutBoundsNoOverflow(t *testing.T) {
	fonts, c := loadTestFixtures(t)
	doc := newSVGDoc(fonts, 840, 412, "check")

	discW := doc.measure("mono", c.Brand.Disciplines, 10.5, 22)
	urlW := doc.measure("mono", c.Brand.URLDisplay, 11, 15)
	if 32+discW+24 > 808-urlW {
		t.Errorf("hero bottom rail overlaps: leftEnd=%.1f rightStart=%.1f", 32+discW, 808-urlW)
	}

	featTitleW := doc.measure("display", c.Featured.Title, 28, -4)
	if 32+featTitleW > 808 {
		t.Errorf("featured title overflows: %.1f", 32+featTitleW)
	}
	featDescW := doc.measure("sans", c.Featured.Desc, 14.5, 0)
	if 32+featDescW > 808 {
		t.Errorf("featured desc overflows: %.1f", 32+featDescW)
	}

	for _, item := range c.Focus {
		if w := doc.measure("display", item.Title, 21.5, -4); w > 358 {
			t.Errorf("focus %s title overflows 358px: %.1f", item.ID, w)
		}
		for li, line := range item.DescLines {
			if w := doc.measure("sans", line, 13.5, 0); w > 358 {
				t.Errorf("focus %s desc[%d] overflows 358px: %.1f", item.ID, li, w)
			}
		}
		kickW := doc.measure("mono", item.Kicker, 10.5, 40)
		badgeW := doc.measure("mono", item.Badge, 10.5, 30)
		if kickW+16 > 358-badgeW {
			t.Errorf("focus %s header overlaps badge: left=%.1f badge=%.1f", item.ID, kickW, badgeW)
		}
		stackW := doc.measure("mono", item.Stack, 11, 15)
		maxStack := 358.0
		if item.URL != "" {
			maxStack = 358.0 - 18.0
		}
		if stackW > maxStack {
			t.Errorf("focus %s stack overflows %.1fpx: %.1f", item.ID, maxStack, stackW)
		}
	}

	for _, p := range c.Principles {
		if w := doc.measure("sansMed", p.Name, 15, 0); 32+w+24 > 244 {
			t.Errorf("principle %q name collides with desc column: end=%.1f", p.Name, 32+w)
		}
		if w := doc.measure("sans", p.Desc, 14, 0); 244+w > 808 {
			t.Errorf("principle %q desc overflows 808px: end=%.1f", p.Name, 244+w)
		}
	}

	for _, s := range c.Stack {
		if w := doc.measure("mono", strings.ToUpper(s.Group), 11.5, 35); 32+w+24 > 224 {
			t.Errorf("stack %q group collides with items column: end=%.1f", s.Group, 32+w)
		}
		if w := doc.measure("sans", s.Items, 15, 0); 224+w > 808 {
			t.Errorf("stack %q items overflow 808px: end=%.1f", s.Group, 224+w)
		}
	}

	footLeftW := doc.measure("mono", c.Brand.FooterNote, 11, 40)
	footRightW := doc.measure("mono", footerTextRight(c), 11.5, 15)
	if footLeftW+24+footRightW > 776 {
		t.Errorf("footer bottom row overlaps 776px: left=%.1f right=%.1f", footLeftW, footRightW)
	}

	const linkW, linkCardW = 420.0, 414.0
	for i, s := range c.Socials {
		cardX := 0.0
		if i%2 == 1 {
			cardX = 6.0
		}
		if cardX+linkCardW > linkW {
			t.Errorf("link %s card exceeds viewBox: %.1f > %.1f", s.ID, cardX+linkCardW, linkW)
		}
		if w := doc.measure("display", s.Label, 18, -4); w > 358 {
			t.Errorf("link %s title overflows 358px: %.1f", s.ID, w)
		}
		if w := doc.measure("mono", s.Handle, 11, 10); w > 358 {
			t.Errorf("link %s handle overflows 358px: %.1f", s.ID, w)
		}
		kickW := doc.measure("mono", s.Kicker, 10.5, 35)
		if 24+kickW+16 > 358-8 {
			t.Errorf("link %s kicker collides with external arrow: end=%.1f", s.ID, 24+kickW)
		}
	}
}

func TestGeneratedSVGsValidCSPAltParityAndUsedKeyframes(t *testing.T) {
	tmp := t.TempDir()
	srcReadme := filepath.Join("..", "..")
	dstReadme := filepath.Join(tmp, "readme")
	if err := os.MkdirAll(dstReadme, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"glyphs.json", "content.json"} {
		data, err := os.ReadFile(filepath.Join(srcReadme, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dstReadme, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	written, err := generateAll(tmp)
	if err != nil {
		t.Fatalf("generateAll: %v", err)
	}
	if len(written) < 28 {
		t.Fatalf("expected at least 28 generated files, got %d", len(written))
	}

	kfRe := regexp.MustCompile(`@keyframes ([a-zA-Z0-9_-]+)\{`)
	ariaRe := regexp.MustCompile(`aria-label="([^"]*)"`)
	imgRe := regexp.MustCompile(`<img src="assets/([^"]+)-light\.svg" width="[^"]+" alt="([^"]*)">`)

	svgAria := make(map[string]string)
	for _, p := range written {
		if !strings.HasSuffix(p, ".svg") {
			continue
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read %s: %v", p, err)
		}
		var v any
		if err := xml.Unmarshal(raw, &v); err != nil {
			t.Errorf("%s invalid XML: %v", filepath.Base(p), err)
		}
		s := string(raw)
		if strings.Contains(s, "<text") || strings.Contains(s, "@import") || strings.Contains(s, "@font-face") {
			t.Errorf("%s contains non-vector text or external font import", filepath.Base(p))
		}
		if strings.Contains(s, "scale(0.01)") || strings.Contains(s, "scale(0.02)") {
			t.Errorf("%s has over-rounded scale transform", filepath.Base(p))
		}
		if !strings.Contains(s, "prefers-reduced-motion:no-preference") {
			t.Errorf("%s missing reduced-motion guarded motion CSS", filepath.Base(p))
		}
		if strings.Contains(s, `class="rise" fill=`) || strings.Contains(s, `class="lead"`) {
			t.Errorf("%s applies transform animation directly onto transformed text group", filepath.Base(p))
		}
		for _, m := range kfRe.FindAllStringSubmatch(s, -1) {
			name := m[1]
			if !strings.Contains(s, "animation:"+name+" ") {
				t.Errorf("%s defines unused keyframe %q", filepath.Base(p), name)
			}
		}
		am := ariaRe.FindStringSubmatch(s)
		if am == nil {
			t.Errorf("%s missing aria-label", filepath.Base(p))
		} else {
			base := strings.TrimSuffix(strings.TrimSuffix(filepath.Base(p), "-light.svg"), "-dark.svg")
			if strings.HasSuffix(filepath.Base(p), "-light.svg") {
				svgAria[base] = html.UnescapeString(am[1])
			}
		}
	}

	readmeRaw, err := os.ReadFile(filepath.Join(tmp, "README.md"))
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}
	matches := imgRe.FindAllStringSubmatch(string(readmeRaw), -1)
	if len(matches) != len(svgAria) {
		t.Fatalf("README img count %d != light SVG count %d", len(matches), len(svgAria))
	}
	for _, m := range matches {
		base := m[1]
		alt := html.UnescapeString(m[2])
		if got, ok := svgAria[base]; !ok {
			t.Errorf("README references unknown SVG base %q", base)
		} else if got != alt {
			t.Errorf("alt/aria-label mismatch for %s:\n  alt : %q\n  aria: %q", base, alt, got)
		}
	}
}
