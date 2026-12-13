// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package kit

import (
	"context"
	"encoding/json"
	"html/template"
	"net/url"
	"strings"
)

type PublicRequest struct {
	Locale  Locale
	Path    string
	Query   url.Values
	Cursor  bool
	Catalog *Catalog
}

type (
	textKey string
	Palette string
)

type publicKey struct{}

func WithPublicRequest(ctx context.Context, request PublicRequest) context.Context {
	return context.WithValue(ctx, publicKey{}, request)
}

func publicFrom(ctx context.Context) PublicRequest {
	request, _ := ctx.Value(publicKey{}).(PublicRequest)
	if request.Locale == "" {
		request.Locale = DefaultLocale
	}
	return request
}

func (p PublicRequest) text(key textKey, pairs ...string) string {
	if p.Catalog == nil {
		return string(key)
	}
	params := make(map[string]string, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		params[pairs[i]] = pairs[i+1]
	}
	return p.Catalog.Translate(p.Locale, string(key), params)
}

const (
	siteWeb       = "https://itsbagelbot.com"
	siteDashboard = "https://dashboard.itsbagelbot.com"
	siteStats     = "https://stats.itsbagelbot.com"
	siteStatus    = "https://status.itsbagelbot.com"
	siteDocs      = "https://docs.itsbagelbot.com"
	siteTwitch    = "https://twitch.tv/itsbagelbot"
	siteGitHub    = "https://github.com/AdamOusmer/ItsBagelBot"
	BrandPath     = "/brand/v2"
	logoPath      = BrandPath + "/logo.png"
	copyright     = "© 2026 ItsBagelBot"
)

type linkDef struct {
	path, url, key, label string
}

var navDefs = []linkDef{
	{path: "/pricing", key: "pricing"},
	{path: "/guides", key: "guides"},
	{path: "/contact", key: "contact"},
	{url: siteStats, key: "stats"},
	{url: siteStatus, key: "status"},
}

var footerDefs = []struct {
	key   string
	links []linkDef
}{
	{"product", []linkDef{{path: "/pricing", key: "pricing"}, {path: "/guides", key: "guides"}, {path: "/command-builder", key: "builder"}, {path: "/changelog", key: "changelog"}, {path: "/roadmap", key: "roadmap"}}},
	{"company", []linkDef{{path: "/contact", key: "contact"}, {url: siteStats, key: "stats"}, {url: siteStatus, key: "status"}}},
	{"community", []linkDef{{url: siteTwitch, label: "Twitch"}, {url: siteGitHub, label: "GitHub"}, {url: siteDocs, key: "developer"}}},
}

var legalDefs = []linkDef{
	{path: "/privacy", key: "privacy"},
	{path: "/terms", key: "terms"},
	{path: "/creator-terms", key: "creatorTerms"},
}

var flagOverrides = map[Locale]string{"en": "gb", "pt-br": "br"}

func (p PublicRequest) webPath(path string) string {
	if p.Locale == DefaultLocale {
		return siteWeb + path
	}
	return siteWeb + "/" + string(p.Locale) + path
}

func (p PublicRequest) langQuery() string {
	if p.Locale == DefaultLocale {
		return ""
	}
	return "?lang=" + string(p.Locale)
}

func (p PublicRequest) dashboardHref(path string) string {
	query := p.langQuery()
	if query == "" {
		return siteDashboard + path
	}
	separator := "?"
	if strings.Contains(path, "?") {
		separator = "&"
	}
	return siteDashboard + path + separator + query[1:]
}

func (p PublicRequest) links(defs []linkDef, scope textKey) []map[string]any {
	links := make([]map[string]any, 0, len(defs))
	for _, def := range defs {
		href, external := def.url, def.url != ""
		if !external {
			href = p.webPath(def.path)
		}
		label := def.label
		if label == "" {
			label = p.text(scope + "." + textKey(def.key))
		}
		links = append(links, map[string]any{"Href": href, "Label": label, "External": external, "Current": !external && trimmedPath(href) == trimmedPath(siteWeb+p.Path)})
	}
	return links
}

func trimmedPath(href string) string {
	trimmed := strings.TrimRight(href, "/")
	if trimmed == "" {
		return "/"
	}
	return trimmed
}

func (p PublicRequest) localeOptions() []map[string]any {
	options := make([]map[string]any, 0, len(Locales))
	names := map[string]string{}
	if p.Catalog != nil {
		names = p.Catalog.LocaleNames()
	}
	for _, code := range Locales {
		params := url.Values{}
		for key, values := range p.Query {
			params[key] = append([]string(nil), values...)
		}
		params.Set("lang", string(code))
		flag := flagOverrides[code]
		if flag == "" {
			flag = string(code)
		}
		options = append(options, map[string]any{
			"Code":    string(code),
			"Href":    p.Path + "?" + params.Encode(),
			"Label":   strings.ToUpper(string(code)),
			"Title":   names[string(code)],
			"Flag":    flag,
			"Current": code == p.Locale,
		})
	}
	return options
}

func (p PublicRequest) nav(loginHref string, mobileFooter template.HTML) map[string]any {
	home := siteWeb
	if p.Locale != DefaultLocale {
		home += "/" + string(p.Locale) + "/"
	}
	if loginHref == "" {
		loginHref = p.dashboardHref("/auth/login")
	}
	return map[string]any{
		"Brand":        map[string]any{"Title": "ItsBagelBot", "Href": home, "LogoSrc": logoPath, "LogoAlt": ""},
		"Links":        p.links(navDefs, "public.nav"),
		"Cta":          map[string]any{"Href": loginHref, "Label": p.text("public.nav.cta"), "Icon": "twitch"},
		"Label":        p.text("public.nav.aria"),
		"Locales":      p.localeOptions(),
		"LocaleLabel":  p.text("lang.switchAria"),
		"MenuLabels":   map[string]any{"Open": p.text("public.nav.menuOpen"), "Close": p.text("public.nav.menuClose"), "Panel": p.text("public.nav.menu")},
		"MenuMeta":     p.text("public.nav.menuMeta"),
		"MobileFooter": mobileFooter,
	}
}

func (p PublicRequest) footer() map[string]any {
	columns := make([]map[string]any, 0, len(footerDefs))
	for _, column := range footerDefs {
		columns = append(columns, map[string]any{"Title": p.text("public.footer." + textKey(column.key)), "Links": p.links(column.links, "public.footer")})
	}
	return map[string]any{
		"Brand":     map[string]any{"Title": "ItsBagelBot", "LogoSrc": logoPath, "LogoAlt": p.text("public.footer.logoAlt")},
		"Columns":   columns,
		"Legal":     p.links(legalDefs, "public.footer"),
		"Copyright": copyright,
		"Note":      p.text("public.footer.note"),
		"Studio":    p.text("public.footer.studio"),
	}
}

func publicFuncs(ctx context.Context) template.FuncMap {
	request := publicFrom(ctx)
	return template.FuncMap{
		"t": func(key string, pairs ...string) string { return request.text(textKey(key), pairs...) },
		"tHTML": func(key string, pairs ...string) template.HTML {
			return template.HTML(request.text(textKey(key), pairs...))
		},
		"publicLogo":    func() string { return logoPath },
		"publicNav":     request.nav,
		"publicFooter":  request.footer,
		"publicPath":    func() string { return request.Path },
		"publicCursor":  func() bool { return request.Cursor },
		"publicLocale":  func() string { return string(request.Locale) },
		"publicInstall": func() string { return request.dashboardHref("/?install=1") },
		"publicLocales": request.localeOptions,
		"compact": func(raw string) map[string]string {
			value, unit := FormatCompact(raw, request.Locale)
			return map[string]string{"Value": value, "Unit": unit}
		},
		"count": func(raw string) string { return FormatCount(raw, request.Locale) },
		"rate":  func(value float64) string { return FormatRate(value, request.Locale) },
		"hours": func(seconds uint64) string { return FormatHours(seconds, request.Locale) },
	}
}

type Frame struct {
	Page       string
	HideFooter bool
	LoginHref  string
}

func ConfigJSON(value any) template.JS {
	raw, err := json.Marshal(value)
	if err != nil {
		return template.JS("{}")
	}
	return template.JS(raw)
}

type Face struct {
	Name       string
	Size       int
	Palette    string
	Motion     string
	Expression string
	Class      string
	Title      string
	Active     bool
	Gate       bool
	Follow     bool
	Bare       bool
}

func IdleFace(name string, size int, palette Palette) Face {
	return Face{Name: name, Size: size, Palette: string(palette), Motion: "idle", Active: true, Gate: true}
}
