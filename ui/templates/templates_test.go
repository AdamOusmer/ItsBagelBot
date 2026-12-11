// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package uitemplates

import (
	"bytes"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"ItsBagelBot/pkg/codec"
)

type fixture struct {
	Template string
	Props    map[string]any
	Slots    map[string]string
}

var normalisers = []struct {
	pattern *regexp.Regexp
	with    string
}{
	{regexp.MustCompile(`<script type="module" src="[^"]*"></script>`), ""},
	{regexp.MustCompile(`<script type="application/json"[^>]*>[^<]*</script>`), ""},
	{regexp.MustCompile(`\s*/>`), ">"},
	{regexp.MustCompile(`(?s)<!--.*?-->`), ""},
	{regexp.MustCompile(`<!>`), ""},
	{regexp.MustCompile(`\s*=\s*(""|'')`), ""},
	{regexp.MustCompile(`>\s+<`), "><"},
	{regexp.MustCompile(`\s+`), " "},
}

func normalise(markup string) string {
	for _, step := range normalisers {
		markup = step.pattern.ReplaceAllString(markup, step.with)
	}
	return strings.TrimSpace(markup)
}

func canonicalise(node *html.Node) {
	sort.Slice(node.Attr, func(i, j int) bool { return node.Attr[i].Key < node.Attr[j].Key })
	for i, attr := range node.Attr {
		if attr.Key == "class" {
			node.Attr[i].Val = strings.Join(strings.Fields(attr.Val), " ")
		}
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		canonicalise(child)
	}
}

func canonical(markup string) (string, error) {
	context := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := html.ParseFragment(strings.NewReader(normalise(markup)), context)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	for _, node := range nodes {
		canonicalise(node)
		if err := html.Render(&out, node); err != nil {
			return "", err
		}
	}
	return out.String(), nil
}

func render(t *testing.T, root *template.Template, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name+".props.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fx fixture
	if err := codec.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	for slot, markup := range fx.Slots {
		fx.Props[slot] = template.HTML(markup)
	}
	var out bytes.Buffer
	if err := root.ExecuteTemplate(&out, "ui::"+fx.Template, fx.Props); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func matchFixture(t *testing.T, root *template.Template, name string) {
	want, err := os.ReadFile(filepath.Join("testdata", name+".html"))
	if err != nil {
		t.Fatal(err)
	}
	wantCanonical, err := canonical(string(want))
	if err != nil {
		t.Fatal(err)
	}
	gotCanonical, err := canonical(render(t, root, name))
	if err != nil {
		t.Fatal(err)
	}
	if gotCanonical != wantCanonical {
		t.Errorf("markup differs from the Svelte fixture\n got: %s\nwant: %s", gotCanonical, wantCanonical)
	}
}

func TestTemplatesMatchSvelteFixtures(t *testing.T) {
	root, err := parse()
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join("testdata", "*.props.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no fixtures found: %v", err)
	}
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".props.json")
		t.Run(name, func(t *testing.T) { matchFixture(t, root, name) })
	}
}
