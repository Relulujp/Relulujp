package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type GlyphData struct {
	Adv int    `json:"a"`
	D   string `json:"d,omitempty"`
}

type FontData struct {
	UnitsPerEm int                  `json:"upm"`
	Ascent     int                  `json:"ascent"`
	Descent    int                  `json:"descent"`
	Glyphs     map[string]GlyphData `json:"glyphs"`
}

type FontSet map[string]FontData

type Content struct {
	Brand struct {
		Name        string   `json:"name"`
		StudioLabel string   `json:"studioLabel"`
		Location    string   `json:"location"`
		URL         string   `json:"url"`
		URLDisplay  string   `json:"urlDisplay"`
		LeadLines   []string `json:"leadLines"`
		Disciplines string   `json:"disciplines"`
		FooterNote  string   `json:"footerNote"`
	} `json:"brand"`
	Featured struct {
		Kicker     string `json:"kicker"`
		Status     string `json:"status"`
		Live       bool   `json:"live"`
		Title      string `json:"title"`
		Desc       string `json:"desc"`
		URL        string `json:"url"`
		URLDisplay string `json:"urlDisplay"`
		Stack      string `json:"stack"`
		Badge      string `json:"badge"`
	} `json:"featured"`
	Focus []struct {
		ID        string   `json:"id"`
		Kicker    string   `json:"kicker"`
		Badge     string   `json:"badge"`
		Title     string   `json:"title"`
		DescLines []string `json:"descLines"`
		Stack     string   `json:"stack"`
		URL       string   `json:"url"`
	} `json:"focus"`
	Principles []struct {
		Name string `json:"name"`
		Desc string `json:"desc"`
	} `json:"principles"`
	Stack []struct {
		Group string `json:"group"`
		Items string `json:"items"`
	} `json:"stack"`
	Socials []struct {
		ID      string `json:"id"`
		Label   string `json:"label"`
		Kicker  string `json:"kicker"`
		Handle  string `json:"handle"`
		URL     string `json:"url"`
		Primary bool   `json:"primary"`
	} `json:"socials"`
}

type Theme struct {
	Name        string
	Surface     string
	Border      string
	Hairline    string
	SubHairline string
	Ink         string
	Secondary   string
	Muted       string
	Accent      string
	BadgeBg     string
	BadgeBorder string
	MarkBg      string
	IconFill    string
}

var (
	DarkTheme = Theme{
		Name:        "dark",
		Surface:     "#101010",
		Border:      "#232327",
		Hairline:    "#28282d",
		SubHairline: "#1d1d21",
		Ink:         "#f5f5f5",
		Secondary:   "#a4a8b0",
		Muted:       "#6e727b",
		Accent:      "#ff1e3c",
		BadgeBg:     "#19191d",
		BadgeBorder: "#2d2d34",
		MarkBg:      "#1a1a1e",
		IconFill:    "#a4a8b0",
	}
	LightTheme = Theme{
		Name:        "light",
		Surface:     "#f3f2f0",
		Border:      "#dddad4",
		Hairline:    "#d5d2cc",
		SubHairline: "#e3e0da",
		Ink:         "#1b1d21",
		Secondary:   "#52565f",
		Muted:       "#7a7e87",
		Accent:      "#ff1e3c",
		BadgeBg:     "#eae8e3",
		BadgeBorder: "#d2cfc8",
		MarkBg:      "#101010",
		IconFill:    "#52565f",
	}
)

type glyphRef struct {
	font string
	ch   string
}

type svgDoc struct {
	fonts     FontSet
	w, h      float64
	ariaLabel string
	style     string
	extraDefs string
	glyphIDs  map[glyphRef]string
	glyphList []glyphRef
	body      strings.Builder
}

func newSVGDoc(fonts FontSet, w, h float64, ariaLabel string) *svgDoc {
	return &svgDoc{
		fonts:     fonts,
		w:         w,
		h:         h,
		ariaLabel: ariaLabel,
		glyphIDs:  make(map[glyphRef]string),
	}
}

func (d *svgDoc) useGlyph(fontName, ch string) (id string, g GlyphData, ok bool) {
	fd, exists := d.fonts[fontName]
	if !exists {
		return "", GlyphData{}, false
	}
	g, exists = fd.Glyphs[ch]
	if !exists {
		return "", GlyphData{}, false
	}
	if g.D == "" {
		return "", g, true
	}
	ref := glyphRef{font: fontName, ch: ch}
	if id, found := d.glyphIDs[ref]; found {
		return id, g, true
	}
	id = fmt.Sprintf("g%d", len(d.glyphList))
	d.glyphIDs[ref] = id
	d.glyphList = append(d.glyphList, ref)
	return id, g, true
}

func (d *svgDoc) measure(fontName, text string, size, tracking float64) float64 {
	fd, ok := d.fonts[fontName]
	if !ok || fd.UnitsPerEm == 0 {
		return 0
	}
	scale := size / float64(fd.UnitsPerEm)
	runes := []rune(text)
	total := 0.0
	for i, r := range runes {
		g, ok := fd.Glyphs[string(r)]
		if !ok {
			g = fd.Glyphs[" "]
		}
		total += float64(g.Adv)
		if i < len(runes)-1 {
			total += tracking
		}
	}
	return total * scale
}

func fmtF(v float64) string {
	r := math.Round(v*100) / 100
	if r == 0 {
		return "0"
	}
	s := fmt.Sprintf("%.2f", r)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return s
}

func fmtScale(v float64) string {
	r := math.Round(v*100000) / 100000
	if r == 0 {
		return "0"
	}
	s := fmt.Sprintf("%.5f", r)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return s
}

func (d *svgDoc) addText(fontName, text string, x, y, size, tracking float64, fill, align, class string) {
	fd, ok := d.fonts[fontName]
	if !ok || fd.UnitsPerEm == 0 || text == "" {
		return
	}
	scale := size / float64(fd.UnitsPerEm)
	width := d.measure(fontName, text, size, tracking)
	startX := x
	switch align {
	case "right":
		startX = x - width
	case "center":
		startX = x - width/2
	}

	clsAttr := ""
	if class != "" {
		clsAttr = fmt.Sprintf(` class="%s"`, class)
	}
	fmt.Fprintf(&d.body, `<g%s fill="%s" transform="translate(%s %s) scale(%s)">`,
		clsAttr, fill, fmtF(startX), fmtF(y), fmtScale(scale))

	pen := 0.0
	for _, r := range text {
		id, g, found := d.useGlyph(fontName, string(r))
		if !found {
			_, g, _ = d.useGlyph(fontName, " ")
		}
		if id != "" {
			if pen == 0 {
				fmt.Fprintf(&d.body, `<use href="#%s"/>`, id)
			} else {
				fmt.Fprintf(&d.body, `<use href="#%s" x="%s"/>`, id, fmtF(pen))
			}
		}
		pen += float64(g.Adv) + tracking
	}
	d.body.WriteString(`</g>`)
}

// addWordmark draws Relulu.jp with animated stroke outline + fill reveal and crimson period.
func (d *svgDoc) addWordmark(text string, x, y, size, tracking float64, primaryFill, accentFill string, animate bool) {
	fd := d.fonts["display"]
	scale := size / float64(fd.UnitsPerEm)

	if animate {
		// Stroke draw layer
		fmt.Fprintf(&d.body, `<g class="wm-stroke" fill="none" stroke-width="18" stroke-linecap="round" stroke-linejoin="round" transform="translate(%s %s) scale(%s)">`,
			fmtF(x), fmtF(y), fmtScale(scale))
		pen := 0.0
		idx := 0
		for _, r := range text {
			g := fd.Glyphs[string(r)]
			if g.D != "" {
				stroke := primaryFill
				if r == '.' {
					stroke = accentFill
				}
				delay := float64(idx) * 0.04
				fmt.Fprintf(&d.body, `<path pathLength="1" stroke="%s" style="animation-delay:%ss" transform="translate(%s 0)" d="%s"/>`,
					stroke, fmtF(delay), fmtF(pen), g.D)
				idx++
			}
			pen += float64(g.Adv) + tracking
		}
		d.body.WriteString(`</g>`)

		// Fill reveal layer
		fmt.Fprintf(&d.body, `<g class="wm-fill" transform="translate(%s %s) scale(%s)">`,
			fmtF(x), fmtF(y), fmtScale(scale))
		pen = 0.0
		idx = 0
		for _, r := range text {
			id, g, _ := d.useGlyph("display", string(r))
			if id != "" {
				fill := primaryFill
				if r == '.' {
					fill = accentFill
				}
				delay := 0.32 + float64(idx)*0.035
				fmt.Fprintf(&d.body, `<use href="#%s" x="%s" fill="%s" style="animation-delay:%ss"/>`,
					id, fmtF(pen), fill, fmtF(delay))
				idx++
			}
			pen += float64(g.Adv) + tracking
		}
		d.body.WriteString(`</g>`)
		return
	}

	// Static crisp wordmark (for footer)
	fmt.Fprintf(&d.body, `<g transform="translate(%s %s) scale(%s)">`, fmtF(x), fmtF(y), fmtScale(scale))
	pen := 0.0
	for _, r := range text {
		id, g, _ := d.useGlyph("display", string(r))
		if id != "" {
			fill := primaryFill
			if r == '.' {
				fill = accentFill
			}
			fmt.Fprintf(&d.body, `<use href="#%s" x="%s" fill="%s"/>`, id, fmtF(pen), fill)
		}
		pen += float64(g.Adv) + tracking
	}
	d.body.WriteString(`</g>`)
}

// addMark draws Relulu.jp's official diagonal-split geometric mark from W:\HP\Relulu.
func (d *svgDoc) addMark(x, y, size float64, t Theme, class string) {
	s := size / 32.0
	clsAttr := ""
	if class != "" {
		clsAttr = fmt.Sprintf(` class="%s"`, class)
	}
	fmt.Fprintf(&d.body,
		`<g%s transform="translate(%s %s) scale(%s)"><rect width="32" height="32" rx="2" fill="%s"/><polygon points="8,8 21.6,8 12.8,16.8 15.2,19.2 24,10.4 24,24 8,24" fill="%s"/></g>`,
		clsAttr, fmtF(x), fmtF(y), fmtF(s), t.MarkBg, t.Accent)
}

func (d *svgDoc) addExternalArrow(x, y float64, stroke string) {
	fmt.Fprintf(&d.body,
		`<path d="M%s %s L%s %s M%s %s H%s V%s" fill="none" stroke="%s" stroke-width="1.35" stroke-linecap="square" stroke-linejoin="miter"/>`,
		fmtF(x), fmtF(y+7), fmtF(x+7), fmtF(y),
		fmtF(x+2), fmtF(y), fmtF(x+7), fmtF(y+5),
		stroke)
}

func (d *svgDoc) addCardFrame(x, y, w, h float64, t Theme) {
	fmt.Fprintf(&d.body, `<rect x="%s" y="%s" width="%s" height="%s" rx="2" fill="%s" stroke="%s" stroke-width="1"/>`,
		fmtF(x+0.5), fmtF(y+0.5), fmtF(w-1), fmtF(h-1), t.Surface, t.Border)
}

func (d *svgDoc) addBadge(rightX, baselineY float64, text string, t Theme, accent bool) {
	const fontSize = 10.5
	const tracking = 45.0
	tw := d.measure("mono", text, fontSize, tracking)
	padX := 8.0
	bw := tw + padX*2
	bh := 20.0
	bx := rightX - bw
	by := baselineY - 13.5
	bg := t.BadgeBg
	border := t.BadgeBorder
	ink := t.Muted
	if accent {
		border = t.Accent
		ink = t.Accent
	}
	fmt.Fprintf(&d.body, `<rect x="%s" y="%s" width="%s" height="%s" rx="2" fill="%s" stroke="%s" stroke-width="1"/>`,
		fmtF(bx+0.5), fmtF(by+0.5), fmtF(bw-1), fmtF(bh-1), bg, border)
	d.addText("mono", text, bx+padX, baselineY, fontSize, tracking, ink, "left", "")
}

func (d *svgDoc) addBeaconDot(cx, cy, r float64, fill string) {
	fmt.Fprintf(&d.body, `<circle class="ping" cx="%s" cy="%s" r="%s" fill="none" stroke="%s" stroke-width="1.2"/>`,
		fmtF(cx), fmtF(cy), fmtF(r), fill)
	fmt.Fprintf(&d.body, `<circle cx="%s" cy="%s" r="%s" fill="%s"/>`,
		fmtF(cx), fmtF(cy), fmtF(r), fill)
}

func (d *svgDoc) beginAnim(class string, delaySec float64) {
	if delaySec > 0 {
		fmt.Fprintf(&d.body, `<g class="%s" style="animation-delay:%ss">`, class, fmtF(delaySec))
	} else {
		fmt.Fprintf(&d.body, `<g class="%s">`, class)
	}
}

func (d *svgDoc) endAnim() {
	d.body.WriteString(`</g>`)
}

func (d *svgDoc) addWipeRect(x, y, w, h float64, fill, class string, delaySec float64) {
	if delaySec > 0 {
		fmt.Fprintf(&d.body, `<rect class="%s" style="animation-delay:%ss" x="%s" y="%s" width="%s" height="%s" fill="%s"/>`,
			class, fmtF(delaySec), fmtF(x), fmtF(y), fmtF(w), fmtF(h), fill)
	} else {
		fmt.Fprintf(&d.body, `<rect class="%s" x="%s" y="%s" width="%s" height="%s" fill="%s"/>`,
			class, fmtF(x), fmtF(y), fmtF(w), fmtF(h), fill)
	}
}

const commonMotionCSS = `@media (prefers-reduced-motion:no-preference){` +
	`@keyframes rise{from{opacity:0;transform:translateY(8px)}to{opacity:1;transform:translateY(0)}}` +
	`@keyframes fade{from{opacity:0}to{opacity:1}}` +
	`@keyframes wipeX{from{transform:scaleX(0)}to{transform:scaleX(1)}}` +
	`@keyframes wipeY{from{transform:scaleY(0)}to{transform:scaleY(1)}}` +
	`@keyframes ping{0%{transform:scale(1);opacity:.65}65%{transform:scale(2.6);opacity:0}100%{transform:scale(2.6);opacity:0}}` +
	`.rise{animation:rise .55s cubic-bezier(.22,1,.36,1) both}` +
	`.fade{animation:fade .48s ease-out both}` +
	`.wx{transform-box:fill-box;transform-origin:0 50%;animation:wipeX .62s cubic-bezier(.22,1,.36,1) both}` +
	`.wy{transform-box:fill-box;transform-origin:50% 0;animation:wipeY .48s cubic-bezier(.22,1,.36,1) both}` +
	`.ping{transform-box:fill-box;transform-origin:50% 50%;animation:ping 2.8s cubic-bezier(.22,1,.36,1) infinite}` +
	`}`

func (d *svgDoc) render() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s" role="img" aria-label="%s">`,
		fmtF(d.w), fmtF(d.h), fmtF(d.w), fmtF(d.h), html.EscapeString(d.ariaLabel))
	if d.style != "" {
		fmt.Fprintf(&sb, `<style>%s</style>`, d.style)
	}
	if len(d.glyphList) > 0 || d.extraDefs != "" {
		sb.WriteString(`<defs>`)
		sb.WriteString(d.extraDefs)
		for i, ref := range d.glyphList {
			g := d.fonts[ref.font].Glyphs[ref.ch]
			fmt.Fprintf(&sb, `<path id="g%d" d="%s"/>`, i, g.D)
		}
		sb.WriteString(`</defs>`)
	}
	sb.WriteString(d.body.String())
	sb.WriteString(`</svg>`)
	return sb.String()
}

func buildHero(fonts FontSet, c Content, t Theme) string {
	const w, h = 840.0, 412.0
	aria := fmt.Sprintf("%s — %s (%s) — %s", c.Brand.Name, c.Brand.StudioLabel, c.Brand.Location, strings.Join(c.Brand.LeadLines, " "))
	doc := newSVGDoc(fonts, w, h, aria)
	doc.extraDefs = fmt.Sprintf(
		`<clipPath id="rc"><rect x="32" y="214" width="776" height="4"/></clipPath>`+
			`<linearGradient id="sg" x1="0" y1="0" x2="1" y2="0">`+
			`<stop offset="0%%" stop-color="%s" stop-opacity="0"/>`+
			`<stop offset="50%%" stop-color="%s" stop-opacity=".85"/>`+
			`<stop offset="100%%" stop-color="%s" stop-opacity="0"/>`+
			`</linearGradient>`,
		t.Accent, t.Accent, t.Accent)
	doc.style = `.wm-stroke path{opacity:0}.wm-fill use{opacity:1}.ping{opacity:0}.sweep{opacity:0}` +
		`@media (prefers-reduced-motion:no-preference){` +
		`@keyframes draw{0%{stroke-dashoffset:1;opacity:1}76%{stroke-dashoffset:0;opacity:1}100%{stroke-dashoffset:0;opacity:0}}` +
		`@keyframes fillIn{from{opacity:0}to{opacity:1}}` +
		`@keyframes wipeX{from{transform:scaleX(0)}to{transform:scaleX(1)}}` +
		`@keyframes rise{from{opacity:0;transform:translateY(8px)}to{opacity:1;transform:translateY(0)}}` +
		`@keyframes fade{from{opacity:0}to{opacity:1}}` +
		`@keyframes ping{0%{transform:scale(1);opacity:.65}65%{transform:scale(2.6);opacity:0}100%{transform:scale(2.6);opacity:0}}` +
		`@keyframes sweep{0%{transform:translateX(-110px);opacity:0}10%{opacity:1}26%{transform:translateX(810px);opacity:1}32%{transform:translateX(810px);opacity:0}100%{transform:translateX(810px);opacity:0}}` +
		`.wm-stroke path{stroke-dasharray:1 1;animation:draw .82s cubic-bezier(.55,0,.2,1) both}` +
		`.wm-fill use{animation:fillIn .36s ease-out both}` +
		`.wx{transform-box:fill-box;transform-origin:0 50%;animation:wipeX .62s cubic-bezier(.22,1,.36,1) both}` +
		`.rise{animation:rise .55s cubic-bezier(.22,1,.36,1) both}` +
		`.fade{animation:fade .48s ease-out both}` +
		`.ping{transform-box:fill-box;transform-origin:50% 50%;animation:ping 2.8s cubic-bezier(.22,1,.36,1) infinite}` +
		`.sweep{animation:sweep 6.4s cubic-bezier(.4,0,.2,1) 1.4s infinite}` +
		`}`

	doc.addCardFrame(0, 0, w, h, t)

	// Top architectural header row (immediately anchored at t=0, live crimson beacon ring)
	doc.addMark(32, 34, 28, t, "")
	statusText := fmt.Sprintf("%s  ·  %s", c.Brand.StudioLabel, c.Brand.Location)
	statusW := doc.measure("mono", statusText, 11.5, 50)
	doc.addBeaconDot(808-statusW-14, 48, 3.5, t.Accent)
	doc.addText("mono", statusText, 808, 52, 11.5, 50, t.Secondary, "right", "")

	// Monumental animated wordmark
	doc.addWordmark(c.Brand.Name, 32, 182, 74, -8, t.Ink, t.Accent, true)

	// Animated hairline rule + crimson index bar + ambient architectural highlight sweep
	doc.addWipeRect(32, 216, 776, 1, t.Hairline, "wx", 0.40)
	doc.addWipeRect(32, 215.5, 44, 2, t.Accent, "wx", 0.34)
	doc.body.WriteString(`<g clip-path="url(#rc)"><rect class="sweep" x="32" y="215.5" width="96" height="2" fill="url(#sg)"/></g>`)

	// Two-line lead statement with staggered architectural glide
	for i, line := range c.Brand.LeadLines {
		doc.beginAnim("rise", 0.54+float64(i)*0.10)
		doc.addText("sans", line, 32, 260+float64(i)*30, 18.5, 0, t.Ink, "left", "")
		doc.endAnim()
	}

	// Bottom architectural rail
	doc.addWipeRect(32, 338, 776, 1, t.SubHairline, "wx", 0.68)
	doc.beginAnim("fade", 0.78)
	doc.addText("mono", c.Brand.Disciplines, 32, 374, 10.5, 22, t.Muted, "left", "")
	doc.addText("mono", c.Brand.URLDisplay, 808, 374, 11, 15, t.Secondary, "right", "")
	doc.endAnim()

	return doc.render()
}

func buildSectionHeader(fonts FontSet, title, meta string, t Theme) string {
	const w, h = 840.0, 68.0
	doc := newSVGDoc(fonts, w, h, title+" — "+meta)
	doc.style = commonMotionCSS
	doc.addWipeRect(0, 26, 3, 20, t.Accent, "wy", 0.04)
	doc.beginAnim("rise", 0.08)
	doc.addText("display", title, 14, 44, 24, 0, t.Ink, "left", "")
	doc.endAnim()
	doc.beginAnim("fade", 0.14)
	doc.addText("mono", meta, 840, 42, 11, 50, t.Muted, "right", "")
	doc.endAnim()
	doc.addWipeRect(0, 60, 840, 1, t.Hairline, "wx", 0.12)
	return doc.render()
}

func buildFeaturedTile(fonts FontSet, c Content, t Theme) string {
	const w, h = 840.0, 182.0
	f := c.Featured
	aria := fmt.Sprintf("%s — %s — %s", f.Title, f.Desc, f.Stack)
	doc := newSVGDoc(fonts, w, h, aria)
	doc.style = `.ping{opacity:0}` + commonMotionCSS
	doc.addCardFrame(0, 0, w, h, t)

	// Top row with live crimson beacon
	kickerX := 32.0
	if f.Live {
		doc.addBeaconDot(36, 36, 3.5, t.Accent)
		kickerX = 48.0
	}
	doc.beginAnim("fade", 0.05)
	doc.addText("mono", fmt.Sprintf("%s  ·  %s", f.Kicker, f.Status), kickerX, 40, 11, 45, t.Secondary, "left", "")
	doc.addText("mono", f.URLDisplay, 794, 40, 11.5, 15, t.Muted, "right", "")
	doc.addExternalArrow(801, 32, t.Muted)
	doc.endAnim()

	// Main title + desc with follow-through glide
	doc.beginAnim("rise", 0.12)
	doc.addText("display", f.Title, 32, 92, 28, -4, t.Ink, "left", "")
	doc.endAnim()
	doc.beginAnim("rise", 0.20)
	doc.addText("sans", f.Desc, 32, 124, 14.5, 0, t.Secondary, "left", "")
	doc.endAnim()

	// Bottom metadata row
	doc.addWipeRect(32, 142, 776, 1, t.SubHairline, "wx", 0.24)
	doc.beginAnim("fade", 0.30)
	doc.addText("mono", f.Stack, 32, 166, 11.5, 15, t.Muted, "left", "")
	doc.addBadge(808, 166, f.Badge, t, true)
	doc.endAnim()

	return doc.render()
}

func buildFocusTile(fonts FontSet, idx int, c Content, t Theme) string {
	const w, h = 420.0, 196.0
	item := c.Focus[idx]
	isRight := idx%2 == 1
	cardX := 0.0
	if isRight {
		cardX = 6.0
	}
	const cardW = 414.0
	padL := cardX + 28.0
	padR := cardX + cardW - 28.0
	baseDelay := float64(idx) * 0.09

	aria := fmt.Sprintf("%s — %s — %s", item.Title, strings.Join(item.DescLines, " "), item.Stack)
	doc := newSVGDoc(fonts, w, h, aria)
	doc.style = commonMotionCSS
	doc.addCardFrame(cardX, 0, cardW, h, t)

	// Top kicker without index numbers
	doc.beginAnim("fade", baseDelay)
	doc.addText("mono", item.Kicker, padL, 38, 10.5, 40, t.Secondary, "left", "")
	doc.addText("mono", item.Badge, padR, 38, 10.5, 30, t.Muted, "right", "")
	doc.endAnim()

	// Title
	doc.beginAnim("rise", baseDelay+0.08)
	doc.addText("display", item.Title, padL, 84, 21.5, -4, t.Ink, "left", "")
	doc.endAnim()

	// Description lines
	doc.beginAnim("rise", baseDelay+0.16)
	for i, line := range item.DescLines {
		doc.addText("sans", line, padL, 114+float64(i)*21, 13.5, 0, t.Secondary, "left", "")
	}
	doc.endAnim()

	// Bottom rail
	doc.addWipeRect(padL, 156, padR-padL, 1, t.SubHairline, "wx", baseDelay+0.22)
	doc.beginAnim("fade", baseDelay+0.28)
	doc.addText("mono", item.Stack, padL, 178, 11, 15, t.Muted, "left", "")
	doc.endAnim()

	return doc.render()
}

func buildPrinciples(fonts FontSet, c Content, t Theme) string {
	const w = 840.0
	const headerH = 80.0
	const rowH = 60.0
	h := headerH + float64(len(c.Principles))*rowH + 16.0

	parts := make([]string, 0, len(c.Principles))
	for _, p := range c.Principles {
		parts = append(parts, p.Name+": "+p.Desc)
	}
	doc := newSVGDoc(fonts, w, h, "Principles — "+strings.Join(parts, " / "))
	doc.style = commonMotionCSS
	doc.addCardFrame(0, 0, w, h, t)

	// Card Header
	doc.addWipeRect(32, 34, 3, 20, t.Accent, "wy", 0.04)
	doc.beginAnim("rise", 0.08)
	doc.addText("display", "Principles", 46, 52, 24, 0, t.Ink, "left", "")
	doc.endAnim()
	doc.beginAnim("fade", 0.14)
	doc.addText("mono", "INVARIANTS", 808, 50, 11, 45, t.Muted, "right", "")
	doc.endAnim()
	doc.addWipeRect(32, 74, 776, 1, t.Hairline, "wx", 0.12)

	for i, p := range c.Principles {
		rowTop := headerH + float64(i)*rowH
		rowDelay := 0.14 + float64(i)*0.075
		if i > 0 {
			doc.addWipeRect(32, rowTop, 776, 1, t.SubHairline, "wx", rowDelay-0.04)
		}
		baseY := rowTop + 36
		doc.beginAnim("rise", rowDelay)
		doc.addText("sansMed", p.Name, 32, baseY, 15, 0, t.Ink, "left", "")
		doc.addText("sans", p.Desc, 244, baseY, 14, 0, t.Secondary, "left", "")
		doc.endAnim()
	}

	return doc.render()
}

func buildStack(fonts FontSet, c Content, t Theme) string {
	const w = 840.0
	const headerH = 80.0
	const rowH = 58.0
	h := headerH + float64(len(c.Stack))*rowH + 16.0

	parts := make([]string, 0, len(c.Stack))
	for _, s := range c.Stack {
		parts = append(parts, s.Group+": "+s.Items)
	}
	doc := newSVGDoc(fonts, w, h, "Stack — "+strings.Join(parts, " / "))
	doc.style = commonMotionCSS
	doc.addCardFrame(0, 0, w, h, t)

	// Card Header
	doc.addWipeRect(32, 34, 3, 20, t.Accent, "wy", 0.04)
	doc.beginAnim("rise", 0.08)
	doc.addText("display", "Stack", 46, 52, 24, 0, t.Ink, "left", "")
	doc.endAnim()
	doc.beginAnim("fade", 0.14)
	doc.addText("mono", "TOOLS & LANGUAGES", 808, 50, 11, 45, t.Muted, "right", "")
	doc.endAnim()
	doc.addWipeRect(32, 74, 776, 1, t.Hairline, "wx", 0.12)

	for i, s := range c.Stack {
		rowTop := headerH + float64(i)*rowH
		rowDelay := 0.14 + float64(i)*0.08
		if i > 0 {
			doc.addWipeRect(32, rowTop, 776, 1, t.SubHairline, "wx", rowDelay-0.04)
		}
		baseY := rowTop + 35
		doc.beginAnim("rise", rowDelay)
		doc.addText("mono", strings.ToUpper(s.Group), 32, baseY-1, 11.5, 35, t.Muted, "left", "")
		doc.addText("sans", s.Items, 224, baseY, 15, 0, t.Ink, "left", "")
		doc.endAnim()
	}

	return doc.render()
}

func buildFooter(fonts FontSet, c Content, t Theme) string {
	const w, h = 840.0, 148.0
	doc := newSVGDoc(fonts, w, h, fmt.Sprintf("%s — %s", c.Brand.Name, c.Brand.URLDisplay))
	doc.style = commonMotionCSS
	doc.addCardFrame(0, 0, w, h, t)

	doc.beginAnim("rise", 0.06)
	doc.addMark(32, 34, 24, t, "")
	doc.addWordmark(c.Brand.Name, 68, 54, 24, -4, t.Ink, t.Accent, false)
	doc.endAnim()

	doc.addWipeRect(32, 84, 776, 1, t.Hairline, "wx", 0.14)
	doc.addWipeRect(32, 83.5, 28, 2, t.Accent, "wx", 0.10)

	doc.beginAnim("fade", 0.22)
	doc.addText("mono", c.Brand.FooterNote, 32, 118, 11, 40, t.Muted, "left", "")
	doc.addText("mono", c.Brand.URLDisplay, 808, 118, 11.5, 15, t.Secondary, "right", "")
	doc.endAnim()

	return doc.render()
}

func (d *svgDoc) addSocialIcon(id string, x, y, size float64, color string) {
	s := size / 24.0
	switch id {
	case "web":
		fmt.Fprintf(&d.body, `<g transform="translate(%s %s) scale(%s)" fill="none" stroke="%s" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9.5"/><path d="M2.5 12h19"/><path d="M12 2.5a14.5 14.5 0 0 1 0 19 14.5 14.5 0 0 1 0-19Z"/></g>`,
			fmtF(x), fmtF(y), fmtScale(s), color)
	case "x":
		fmt.Fprintf(&d.body, `<g transform="translate(%s %s) scale(%s)" fill="%s"><path d="M18.244 2.25h3.308l-7.227 8.26 8.502 11.24H16.17l-5.214-6.817L4.99 21.75H1.68l7.73-8.835L1.254 2.25H8.08l4.713 6.231zm-1.161 17.52h1.833L7.084 4.126H5.117z"/></g>`,
			fmtF(x), fmtF(y), fmtScale(s), color)
	case "twitch":
		fmt.Fprintf(&d.body, `<g transform="translate(%s %s) scale(%s)" fill="%s"><path d="M4.285 2 2 5.714v13.715h5.143V22l2.571-2.571h3.857L22 11V2H4.285zm16 8.286-3.428 3.428h-4.571l-3 3v-3H5.714V3.714h14.571v6.572zM16.286 6.286h-1.715v4.857h1.715V6.286zm-4.572 0H10v4.857h1.714V6.286z"/></g>`,
			fmtF(x), fmtF(y), fmtScale(s), color)
	}
}

func buildLinkCard(fonts FontSet, idx int, c Content, t Theme) string {
	const w, h = 280.0, 118.0
	const cardW = 274.0
	item := c.Socials[idx]
	cardX := float64(idx) * 3.0
	padL := cardX + 22.0
	padR := cardX + cardW - 22.0
	baseDelay := float64(idx) * 0.08

	aria := fmt.Sprintf("%s — %s (%s)", item.Label, item.Kicker, item.Handle)
	doc := newSVGDoc(fonts, w, h, aria)
	doc.style = commonMotionCSS
	doc.addCardFrame(cardX, 0, cardW, h, t)

	iconColor := t.Secondary
	arrowColor := t.Muted
	if item.Primary {
		doc.addWipeRect(cardX+1, 1, cardW-2, 2.5, t.Accent, "wx", baseDelay+0.04)
		iconColor = t.Accent
		arrowColor = t.Accent
	}

	doc.beginAnim("fade", baseDelay)
	doc.addSocialIcon(item.ID, padL, 20, 16, iconColor)
	doc.addText("mono", item.Kicker, padL+24, 32, 10.5, 35, t.Secondary, "left", "")
	doc.addExternalArrow(padR-8, 24, arrowColor)
	doc.endAnim()

	doc.beginAnim("rise", baseDelay+0.08)
	doc.addText("display", item.Label, padL, 70, 18, -4, t.Ink, "left", "")
	doc.endAnim()

	doc.addWipeRect(padL, 84, padR-padL, 1, t.SubHairline, "wx", baseDelay+0.14)
	doc.beginAnim("fade", baseDelay+0.20)
	doc.addText("mono", item.Handle, padL, 104, 11, 10, t.Muted, "left", "")
	doc.endAnim()

	return doc.render()
}

func pictureTag(base, width, alt string) string {
	return fmt.Sprintf(`<picture><source media="(prefers-color-scheme: dark)" srcset="assets/%s-dark.svg"><img src="assets/%s-light.svg" width="%s" alt="%s"></picture>`,
		base, base, width, html.EscapeString(alt))
}

func buildReadme(c Content) string {
	var sb strings.Builder

	// Hero
	heroAlt := fmt.Sprintf("%s — %s (%s) — %s", c.Brand.Name, c.Brand.StudioLabel, c.Brand.Location, strings.Join(c.Brand.LeadLines, " "))
	fmt.Fprintf(&sb, "<a href=\"%s\">%s</a>\n\n", c.Brand.URL, pictureTag("hero", "100%", heroAlt))

	// Studio & Focus
	sb.WriteString("<!-- focus:start -->\n")
	fmt.Fprintf(&sb, "%s\n", pictureTag("focus", "100%", "Studio & Focus"))
	featAlt := fmt.Sprintf("%s — %s (%s)", c.Featured.Title, c.Featured.Desc, c.Featured.Stack)
	fmt.Fprintf(&sb, "<a href=\"%s\">%s</a>\n\n", c.Featured.URL, pictureTag("tile-studio", "100%", featAlt))

	for i := 0; i < len(c.Focus); i += 2 {
		left := c.Focus[i]
		leftAlt := fmt.Sprintf("%s — %s (%s)", left.Title, strings.Join(left.DescLines, " "), left.Stack)
		if i+1 < len(c.Focus) {
			right := c.Focus[i+1]
			rightAlt := fmt.Sprintf("%s — %s (%s)", right.Title, strings.Join(right.DescLines, " "), right.Stack)
			fmt.Fprintf(&sb, "<a href=\"%s\">%s</a><a href=\"%s\">%s</a>\n",
				left.URL, pictureTag("tile-"+left.ID, "50%", leftAlt),
				right.URL, pictureTag("tile-"+right.ID, "50%", rightAlt))
		} else {
			fmt.Fprintf(&sb, "<a href=\"%s\">%s</a>\n", left.URL, pictureTag("tile-"+left.ID, "100%", leftAlt))
		}
	}
	sb.WriteString("<!-- focus:end -->\n\n")

	// Principles
	sb.WriteString("<!-- principles:start -->\n")
	pParts := make([]string, 0, len(c.Principles))
	for _, p := range c.Principles {
		pParts = append(pParts, p.Name+": "+p.Desc)
	}
	fmt.Fprintf(&sb, "%s\n", pictureTag("principles", "100%", "Principles — "+strings.Join(pParts, " / ")))
	sb.WriteString("<!-- principles:end -->\n\n")

	// Stack
	sb.WriteString("<!-- stack:start -->\n")
	sParts := make([]string, 0, len(c.Stack))
	for _, s := range c.Stack {
		sParts = append(sParts, s.Group+": "+s.Items)
	}
	fmt.Fprintf(&sb, "%s\n", pictureTag("stack", "100%", "Stack — "+strings.Join(sParts, " / ")))
	sb.WriteString("<!-- stack:end -->\n\n")

	// Links
	sb.WriteString("<!-- links:start -->\n")
	fmt.Fprintf(&sb, "%s\n", pictureTag("links", "100%", "Links — OFFICIAL CHANNELS"))
	for _, s := range c.Socials {
		alt := fmt.Sprintf("%s — %s (%s)", s.Label, s.Kicker, s.Handle)
		fmt.Fprintf(&sb, "<a href=\"%s\">%s</a>", s.URL, pictureTag("link-"+s.ID, "33.33%", alt))
	}
	sb.WriteString("\n<!-- links:end -->\n\n")

	// Footer
	footerAlt := fmt.Sprintf("%s — %s", c.Brand.Name, c.Brand.URLDisplay)
	fmt.Fprintf(&sb, "<a href=\"%s\">%s</a>\n", c.Brand.URL, pictureTag("footer", "100%", footerAlt))

	return sb.String()
}

func generateAll(rootDir string) ([]string, error) {
	readmeDir := filepath.Join(rootDir, "readme")
	assetsDir := filepath.Join(rootDir, "assets")

	glyphBytes, err := os.ReadFile(filepath.Join(readmeDir, "glyphs.json"))
	if err != nil {
		return nil, fmt.Errorf("read glyphs.json: %w", err)
	}
	var fonts FontSet
	if err := json.Unmarshal(glyphBytes, &fonts); err != nil {
		return nil, fmt.Errorf("parse glyphs.json: %w", err)
	}

	contentBytes, err := os.ReadFile(filepath.Join(readmeDir, "content.json"))
	if err != nil {
		return nil, fmt.Errorf("read content.json: %w", err)
	}
	var content Content
	if err := json.Unmarshal(contentBytes, &content); err != nil {
		return nil, fmt.Errorf("parse content.json: %w", err)
	}

	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		return nil, fmt.Errorf("mkdir assets: %w", err)
	}

	files := make(map[string]string)
	for _, theme := range []Theme{DarkTheme, LightTheme} {
		suf := "-" + theme.Name + ".svg"
		files["hero"+suf] = buildHero(fonts, content, theme)
		files["focus"+suf] = buildSectionHeader(fonts, "Studio & Focus", "DISCIPLINES", theme)
		files["tile-studio"+suf] = buildFeaturedTile(fonts, content, theme)
		for i, item := range content.Focus {
			files["tile-"+item.ID+suf] = buildFocusTile(fonts, i, content, theme)
		}
		files["principles"+suf] = buildPrinciples(fonts, content, theme)
		files["stack"+suf] = buildStack(fonts, content, theme)
		files["links"+suf] = buildSectionHeader(fonts, "Links", "OFFICIAL CHANNELS", theme)
		for i, s := range content.Socials {
			files["link-"+s.ID+suf] = buildLinkCard(fonts, i, content, theme)
		}
		files["footer"+suf] = buildFooter(fonts, content, theme)
	}

	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)

	written := make([]string, 0, len(names)+1)
	for _, name := range names {
		p := filepath.Join(assetsDir, name)
		if err := os.WriteFile(p, []byte(files[name]+"\n"), 0o644); err != nil {
			return nil, fmt.Errorf("write %s: %w", name, err)
		}
		written = append(written, p)
	}

	readmePath := filepath.Join(rootDir, "README.md")
	if err := os.WriteFile(readmePath, []byte(buildReadme(content)), 0o644); err != nil {
		return nil, fmt.Errorf("write README.md: %w", err)
	}
	written = append(written, readmePath)
	return written, nil
}

func main() {
	root := flag.String("root", "..", "repository root containing readme/ and assets/")
	flag.Parse()

	written, err := generateAll(*root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("generated %d files in %s\n", len(written), *root)
}
