// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package kit

import (
	"context"
	"html/template"
	"maps"
	"regexp"
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/head/jsonld"

	uitemplates "ItsBagelBot/ui/templates"
)

var frameworkTitleTag = regexp.MustCompile(`<title\s+data-inertia=["']title["']>[^<]*</title>\n?`)

func stripFrameworkTitle(head template.HTML) template.HTML {
	return template.HTML(strings.TrimSpace(frameworkTitleTag.ReplaceAllString(string(head), "")))
}

func ViewFuncs(ctx context.Context) template.FuncMap {
	funcs := uitemplates.Funcs()
	funcs["withoutFrameworkTitle"] = stripFrameworkTitle
	maps.Copy(funcs, publicFuncs(ctx))
	return funcs
}

var PublicBase = head.Head{
	Type:        "website",
	SiteName:    "ItsBagelBot",
	TwitterCard: "summary_large_image",
	Images: []head.Image{{
		URL: siteDashboard + BrandPath + "/og-image.png", Alt: "ItsBagelBot Dashboard", Width: 1200, Height: 630,
	}},
	ThemeColors:   []head.ThemeColor{{Color: "#111113"}},
	TitleTemplate: "%s",
	Manifest:      BrandPath + "/site.webmanifest",
	Icons: []head.Icon{
		{Href: BrandPath + "/favicon-32x32.png", Type: "image/png", Sizes: "32x32"},
		{Href: BrandPath + "/favicon-16x16.png", Type: "image/png", Sizes: "16x16"},
		{Href: BrandPath + "/favicon.ico", Sizes: "any"},
		head.AppleTouchIcon(BrandPath+"/apple-touch-icon.png", "180x180"),
	},
}

type PageHead struct {
	Title, Description, URL string
}

func (p PageHead) Head() head.Head {
	return head.Head{
		Title:       p.Title,
		Description: p.Description,
		Canonical:   head.CanonicalURL(p.URL),
		Meta:        map[string]string{"og:url": p.URL},
	}
}

type ChannelPage struct {
	PageHead
	Locale      Locale
	ChannelName string
	Login       string
}

func (p ChannelPage) Schema() head.Schema {
	return jsonld.Thing{
		"@type":       "WebPage",
		"@id":         p.URL + "#webpage",
		"url":         p.URL,
		"name":        p.Title,
		"description": p.Description,
		"inLanguage":  string(p.Locale),
		"isPartOf":    map[string]any{"@id": siteWeb + "/#website"},
		"publisher":   map[string]any{"@id": siteWeb + "/#organization"},
		"about":       map[string]any{"@type": "Person", "name": p.ChannelName, "url": "https://www.twitch.tv/" + p.Login},
	}
}

func (p ChannelPage) Head() head.Head {
	merged := p.PageHead.Head()
	merged.Schemas = []head.Schema{p.Schema()}
	return merged
}
