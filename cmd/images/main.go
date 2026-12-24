// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"ItsBagelBot/internal/domain/rpc/deploy"
	"ItsBagelBot/pkg/codec"
)

const goListFormat = "{{if .Module}}{{$d := .Dir}}{{$d}}/\n{{range .GoFiles}}{{$d}}/{{.}}\n{{end}}{{range .CgoFiles}}{{$d}}/{{.}}\n{{end}}{{range .EmbedFiles}}{{$d}}/{{.}}\n{{end}}{{end}}"

type imageList []string
type fileSet map[string]struct{}
type filenames []string

type goService struct{ name, pkg, description string }

type standaloneImage struct {
	Image         string `json:"image"`
	Containerfile string `json:"containerfile"`
	Ignorefile    string `json:"ignorefile,omitempty"`
	GoModule      string `json:"go_module,omitempty"`
	Description   string `json:"description"`
}

type rule struct {
	images   []string
	patterns []string
}

type probeTarget struct{ name, moduleDir, pkg string }

type selection struct{ changed, image string }

type sourceProbe func(probeTarget) (fileSet, error)

// Protected services must never enter the public build or signing matrices.
var goServices = []goService{
	{"admin", "app/db/admin", "ItsBagelBot administration data service"},
	{"commands", "app/db/commands", "ItsBagelBot commands data service"},
	{"loyalty", "app/db/loyalty", "ItsBagelBot loyalty data service"},
	{"modules", "app/db/modules", "ItsBagelBot modules data service"},
	{"notifications", "app/db/notifications", "ItsBagelBot notifications data service"},
	{"overlays", "app/db/overlays", "ItsBagelBot overlays data service"},
	{"outgress", "app/twitch/outgress", "ItsBagelBot Twitch egress service"},
	{"projector", "app/projector", "ItsBagelBot settings projection service"},
	{"transactions", "app/db/transactions", "ItsBagelBot transactions data service"},
	{"users", "app/db/users", "ItsBagelBot users data service"},
	{"sesame", "app/twitch/sesame", "ItsBagelBot Twitch event worker (sesame)"},
	{"gossip", "app/gossip", "ItsBagelBot external API gossip service"},
}

var standalone = []standaloneImage{
	{Image: "warp", Containerfile: "app/warp/Containerfile", Description: "Cloudflare WARP client for the gossip untrusted-egress sidecar"},
	{Image: "twitch-ingress", Containerfile: "app/twitch/ingress/Containerfile", Description: "ItsBagelBot Twitch ingress service"},
	{Image: "controls-gateway", Containerfile: "app/controls/gateway/Containerfile", Description: "ItsBagelBot TTS overlay gateway"},
	{Image: "console-dashboard", Containerfile: "web/dashboard/Containerfile", Ignorefile: "web/dashboard/Containerfile.ignore", GoModule: "web/dashboard", Description: "ItsBagelBot console dashboard (Go, Inertia)"},
	{Image: "console-admin", Containerfile: "web/admin/Containerfile", Ignorefile: "web/admin/Containerfile.ignore", GoModule: "web/admin", Description: "ItsBagelBot console admin (Go, Inertia)"},
}

var (
	consoles        = []string{"console-dashboard", "console-admin"}
	elixir          = []string{"twitch-ingress", "controls-gateway"}
	protectedImages = deploy.ProtectedImages()
	neverShipped    = regexp.MustCompile(`(_test\.go|(^|/)(context|README)\.md)$`)
	sharedLocale    = regexp.MustCompile(`^locales/(embed\.go|manifest\.json|[^/]+/chat/)`)
	goNames         []string
	allImageNames   []string
	rules           []rule
)

func init() {
	goNames = make([]string, len(goServices))
	for i, svc := range goServices {
		goNames[i] = svc.name
	}
	allImageNames = slices.Clone(goNames)
	for _, img := range standalone {
		allImageNames = append(allImageNames, img.Image)
	}
	goAndConsoles := append(slices.Clone(goNames), consoles...)
	rules = []rule{
		{allImageNames, []string{".github/workflows/publish-images.yml", "cmd/images/*"}},
		{goAndConsoles, []string{".github/actions/image-go-cache/*", "go.mod", "go.sum", "pkg/policy/go.mod", "pkg/policy/go.sum"}},
		{elixir, []string{"pkg/elixir/nats/*", "pkg/elixir/new_relic/*", "pkg/elixir/cache/*", "pkg/elixir/cowboy/*", "pkg/elixir/startup/*", "pkg/elixir/policy/*", "pkg/elixir/chat_contract/*"}},
		{[]string{"twitch-ingress"}, []string{"pkg/elixir/valkey/*", "pkg/elixir/websocket/*", "pkg/elixir/sift/*", "app/twitch/ingress/*"}},
		{[]string{"controls-gateway"}, []string{"app/controls/gateway/*"}},
		{[]string{"warp"}, []string{"app/warp/*"}},
		{goNames, []string{".containerignore", "app/Containerfile"}},
		{consoles, []string{"locales/manifest.json", "locales/*/chat/*", "locales/*/console/*", "ui/*", "web/console/*", "web/kit/*", "web/tsconfig.base.json", "web/sorted-readdir.mjs"}},
		{[]string{"controls-gateway", "console-dashboard"}, []string{"overlays/*", "brand/motion/gif/symbol/*-256.gif"}},
		{[]string{"console-dashboard"}, []string{"brand/symbols.go", "web/dashboard/*"}},
		{[]string{"console-admin"}, []string{"web/admin/*"}},
	}
}

func (r rule) matches(filename string) bool {
	return slices.ContainsFunc(r.patterns, func(pattern string) bool {
		return matchRule(pattern, filename)
	})
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr, goSources); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer, probe sourceProbe) error {
	fs := flag.NewFlagSet("select-images", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var request selection
	fs.StringVar(&request.changed, "changed", "", "file listing one changed path per line")
	fs.StringVar(&request.image, "image", "", "all or a single image name")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 || (request.changed != "") == (request.image != "") {
		return errors.New("specify exactly one of --changed or --image")
	}
	selected, err := request.resolve(probe)
	if err != nil {
		return err
	}
	return emitPlan(selected, stdout, stderr)
}

func (s selection) resolve(probe sourceProbe) (imageList, error) {
	if s.changed != "" {
		data, err := os.ReadFile(s.changed)
		if err != nil {
			return nil, err
		}
		return selectImages(splitLines(data), probe)
	}
	image := s.image
	if image == "all" {
		return allImageNames, nil
	}
	if slices.Contains(protectedImages, image) {
		return nil, fmt.Errorf("protected image %q cannot be selected directly", image)
	}
	if slices.Contains(allImageNames, image) {
		return []string{image}, nil
	}
	return nil, fmt.Errorf("unknown image %q", image)
}

func selectImages(paths filenames, probe sourceProbe) (imageList, error) {
	chosen := map[string]struct{}{}
	var shared filenames
	for _, p := range paths {
		if neverShipped.MatchString(p) {
			continue
		}
		for _, img := range imagesFor(p) {
			chosen[img] = struct{}{}
		}
		if isSharedGo(p) {
			shared = append(shared, p)
		}
	}
	found, err := importers(shared, probe)
	if err != nil {
		return nil, err
	}
	for _, img := range found {
		chosen[img] = struct{}{}
	}
	return canonicalSubset(chosen), nil
}

func canonicalSubset(chosen map[string]struct{}) []string {
	out := make([]string, 0, len(chosen))
	for _, name := range allImageNames {
		if _, ok := chosen[name]; ok {
			out = append(out, name)
		}
	}
	return out
}

func imagesFor(p string) []string {
	for _, svc := range goServices {
		if strings.HasPrefix(p, svc.pkg+"/") {
			return []string{svc.name}
		}
	}
	i := slices.IndexFunc(rules, func(r rule) bool { return r.matches(p) })
	if i < 0 {
		return nil
	}
	return rules[i].images
}

func matchRule(pattern, name string) bool {
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == name
	}
	rest, ok := strings.CutPrefix(name, parts[0])
	if !ok {
		return false
	}
	if rest, ok = strings.CutSuffix(rest, parts[len(parts)-1]); !ok {
		return false
	}
	for _, mid := range parts[1 : len(parts)-1] {
		if _, rest, ok = strings.Cut(rest, mid); !ok {
			return false
		}
	}
	return true
}

func isSharedGo(p string) bool {
	if neverShipped.MatchString(p) || strings.HasPrefix(p, "pkg/elixir/") {
		return false
	}
	if p == "pkg/policy/go.mod" || p == "pkg/policy/go.sum" {
		return false
	}
	if strings.HasPrefix(p, "pkg/") || strings.HasPrefix(p, "internal/") {
		return true
	}
	return sharedLocale.MatchString(p)
}

func (paths filenames) sourceKeys() fileSet {
	keys := make(fileSet, len(paths)*2)
	for _, p := range paths {
		keys[p] = struct{}{}
		if strings.HasSuffix(p, ".go") {
			keys[path.Dir(p)+"/"] = struct{}{}
		}
	}
	return keys
}

func importers(paths filenames, probe sourceProbe) (imageList, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	keys := paths.sourceKeys()
	var found []string
	for _, target := range goTargets() {
		sources, err := probe(target)
		if err != nil {
			return nil, err
		}
		if sources.overlaps(keys) {
			found = append(found, target.name)
		}
	}
	return found, nil
}

func goTargets() []probeTarget {
	targets := make([]probeTarget, 0, len(goServices)+len(standalone))
	for _, svc := range goServices {
		targets = append(targets, probeTarget{svc.name, ".", "./" + svc.pkg})
	}
	for _, img := range standalone {
		if img.GoModule != "" {
			targets = append(targets, probeTarget{img.Image, img.GoModule, "."})
		}
	}
	return targets
}

func (sources fileSet) overlaps(keys fileSet) bool {
	for key := range keys {
		if _, ok := sources[key]; ok {
			return true
		}
	}
	return false
}

func goSources(target probeTarget) (fileSet, error) {
	cgo := "0"
	if target.moduleDir == "web/dashboard" {
		cgo = "1"
	}
	cmd := exec.Command("go", "list", "-deps", "-f", goListFormat, target.pkg)
	cmd.Dir = target.moduleDir
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), "GOOS=linux", "CGO_ENABLED="+cgo)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list %s (%s): %w", target.pkg, target.moduleDir, err)
	}
	wd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	return parseSourceLines(out, wd), nil
}

func parseSourceLines(out []byte, wd string) fileSet {
	root := strings.TrimSuffix(filepath.ToSlash(wd), "/") + "/"
	sources := fileSet{}
	for _, line := range splitLines(out) {
		if norm := filepath.ToSlash(line); strings.HasPrefix(norm, root) {
			sources[strings.TrimPrefix(norm, root)] = struct{}{}
		}
	}
	return sources
}

func (selected imageList) split() (imageList, imageList) {
	public := make([]string, 0, len(selected))
	protected := make([]string, 0)
	for _, name := range selected {
		if slices.Contains(protectedImages, name) {
			protected = append(protected, name)
			continue
		}
		public = append(public, name)
	}
	return public, protected
}

func (public imageList) goInputs() ([]string, []string) {
	var goPkgs, goLines []string
	for _, svc := range goServices {
		if slices.Contains(public, svc.name) {
			goPkgs = append(goPkgs, "./"+svc.pkg)
			goLines = append(goLines, svc.name+"\t"+svc.description)
		}
	}
	return goPkgs, goLines
}

func (public imageList) standaloneBuilds() []standaloneImage {
	return slices.DeleteFunc(slices.Clone(standalone), func(img standaloneImage) bool {
		return !slices.Contains(public, img.Image)
	})
}

func emitPlan(selected imageList, stdout, stderr io.Writer) error {
	public, protected := selected.split()
	goPkgs, goLines := public.goInputs()
	st := public.standaloneBuilds()
	stJSON, err := codec.Marshal(st)
	if err != nil {
		return err
	}
	imgJSON, err := codec.Marshal(public)
	if err != nil {
		return err
	}
	fmt.Fprintf(stderr, "Selected images: %s\n", public.join(", "))
	fmt.Fprintf(stderr, "Protected images: %s\n", protected.join(", "))
	outputs := [][2]string{
		{"has-changes", strconv.FormatBool(len(public) > 0)},
		{"has-go", strconv.FormatBool(len(goPkgs) > 0)},
		{"has-standalone", strconv.FormatBool(len(st) > 0)},
		{"go-packages", strings.Join(goPkgs, " ")},
		{"go-images", strings.Join(goLines, "\n")},
		{"standalone", string(stJSON)},
		{"images", string(imgJSON)},
		{"protected", protected.join(",")},
	}
	for _, kv := range outputs {
		if _, err := fmt.Fprintf(stdout, "%s<<PLAN_EOF\n%s\nPLAN_EOF\n", kv[0], kv[1]); err != nil {
			return err
		}
	}
	return nil
}

func (items imageList) join(sep string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, sep)
}

func splitLines(raw []byte) []string {
	var out []string
	for _, line := range strings.Split(string(raw), "\n") {
		if line = strings.TrimSuffix(line, "\r"); line != "" {
			out = append(out, line)
		}
	}
	return out
}
