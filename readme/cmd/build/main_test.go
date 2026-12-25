package main

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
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

func TestLayoutBoundsNoOverflow(t *testing.T) {
	fonts, c := loadTestFixtures(t)
	doc := newSVGDoc(fonts, 840, 412, "check")

	// Hero bottom rail clearance: disciplines left vs url right
	discW := doc.measure("mono", c.Brand.Disciplines, 10.5, 22)
	urlW := doc.measure("mono", c.Brand.URLDisplay, 11, 15)
	if 32+discW+24 > 808-urlW {
		t.Errorf("hero bottom rail overlaps: leftEnd=%.1f rightStart=%.1f", 32+discW, 808-urlW)
	}

	// Featured tile width checks
	featTitleW := doc.measure("display", c.Featured.Title, 28, -4)
	if 32+featTitleW > 808 {
		t.Errorf("featured title overflows: %.1f", 32+featTitleW)
	}
	featDescW := doc.measure("sans", c.Featured.Desc, 14.5, 0)
	if 32+featDescW > 808 {
		t.Errorf("featured desc overflows: %.1f", 32+featDescW)
	}

	// Focus 2-col tiles width checks (inner content width = 414 - 56 = 358)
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
	}

	// Principles table bounds
	for _, p := range c.Principles {
		if w := doc.measure("sansMed", p.Name, 15, 0); 32+w+24 > 244 {
			t.Errorf("principle %q name collides with desc column: end=%.1f", p.Name, 32+w)
		}
		if w := doc.measure("sans", p.Desc, 14, 0); 244+w > 808 {
			t.Errorf("principle %q desc overflows 808px: end=%.1f", p.Name, 244+w)
		}
	}

	// Stack table bounds
	for _, s := range c.Stack {
		if w := doc.measure("sans", s.Items, 15, 0); 224+w > 808 {
			t.Errorf("stack %q items overflow 808px: end=%.1f", s.Group, 224+w)
		}
	}

	// Link 3-col cards bounds (cardW=274, inner content width = 274 - 44 = 230)
	for _, s := range c.Socials {
		if w := doc.measure("display", s.Label, 18, -4); w > 230 {
			t.Errorf("link %s title overflows 230px: %.1f", s.ID, w)
		}
		if w := doc.measure("mono", s.Handle, 11, 10); w > 230 {
			t.Errorf("link %s handle overflows 230px: %.1f", s.ID, w)
		}
		kickW := doc.measure("mono", s.Kicker, 10.5, 35)
		if 24+kickW+12 > 230-8 {
			t.Errorf("link %s kicker collides with external arrow: end=%.1f", s.ID, 24+kickW)
		}
	}
}

func TestGeneratedSVGsAreValidXMLAndCSPSafe(t *testing.T) {
	tmp := t.TempDir()
	// Copy readme fixtures into tmp/readme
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
	if len(written) < 20 {
		t.Fatalf("expected at least 20 generated files, got %d", len(written))
	}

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
	}
}
