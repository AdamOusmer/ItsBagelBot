// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package public

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/web"

	"ItsBagelBot/internal/domain/rpc/projection"

	"ItsBagelBot/web/dashboard/handlers/public/directory"
	"ItsBagelBot/web/dashboard/kit"
	"ItsBagelBot/web/dashboard/middleware"
	"ItsBagelBot/web/dashboard/services"
)

const (
	commandsPage = "public.commands"
)

type segment struct {
	login string
	id    string
}

func parseSegment(raw string) segment {
	var parsed segment
	if cleaned := normalizeLogin(raw); isLogin(cleaned) {
		parsed.login = cleaned
	}
	if userIDPattern.MatchString(raw) {
		parsed.id = raw
	}
	return parsed
}

func canonicalLogin(username string) string {
	login := strings.ToLower(username)
	if isLogin(login) {
		return login
	}
	return ""
}

type commandsChannel struct {
	userID      string
	channelName string
}

func redirectCanonical(login string) *web.Response { return redirectTo("/user/" + login) }

func channelFromRecord(found services.ResolvedChannel, login string) (commandsChannel, *web.Response) {
	canonical := canonicalLogin(found.Username)
	if canonical == "" {
		canonical = login
	}
	if canonical != login {
		return commandsChannel{}, redirectCanonical(canonical)
	}
	return commandsChannel{userID: found.UserID, channelName: cmp.Or(found.DisplayName, found.Username, login)}, nil
}

func channelFromID(ctx context.Context, svc *services.Services, userID string) (commandsChannel, *web.Response) {
	if account, err := svc.AccountState(ctx, userID); err == nil {
		if canonical := canonicalLogin(account.Username); canonical != "" {
			return commandsChannel{}, redirectCanonical(canonical)
		}
	}
	return commandsChannel{userID: userID, channelName: "channel " + userID}, nil
}

func resolveChannel(r *web.Request, svc *services.Services, parsed segment, e edge) (commandsChannel, *web.Response) {
	kind := services.LoginMissing
	var found services.LoginLookup
	if parsed.login != "" {
		found = svc.Identity().LookupLogin(r.Context(), parsed.login)
		kind = found.Kind
	}
	switch {
	case kind == services.LoginFound:
		return channelFromRecord(found.Channel, parsed.login)
	case parsed.id != "":
		return channelFromID(r.Context(), svc, parsed.id)
	case kind == services.LoginMissing:
		return commandsChannel{}, notFound(r, e, edgeMissing)
	}
	return commandsChannel{}, notFound(r, e, "")
}

type commandsDirectory struct {
	ChannelName string              `json:"channelName"`
	CreatorCode *string             `json:"creatorCode"`
	Commands    []directory.Command `json:"commands"`
	Modules     []directory.Module  `json:"modules"`
	Degraded    bool                `json:"degraded"`
}

func readDirectory(ctx context.Context, svc *services.Services, channel commandsChannel, locale directory.Locale) commandsDirectory {
	var (
		commands   []projection.CommandView
		modules    []projection.ModuleView
		account    services.AccountState
		commandErr error
		moduleErr  error
		accountErr error
	)
	parallel(
		func() { commands, commandErr = svc.ListCommands(ctx, channel.userID) },
		func() { modules, moduleErr = svc.ListModules(ctx, channel.userID) },
		func() { account, accountErr = svc.AccountState(ctx, channel.userID) },
	)
	if commandErr != nil || moduleErr != nil {
		return commandsDirectory{ChannelName: channel.channelName, Commands: []directory.Command{}, Modules: []directory.Module{}, Degraded: true}
	}
	name, code := channel.channelName, (*string)(nil)
	if accountErr == nil {
		name = cmp.Or(account.DisplayName, account.Username, channel.channelName)
		code = account.CreatorCode
	}
	return commandsDirectory{
		ChannelName: name, CreatorCode: code, Commands: directory.Commands(commands, locale), Modules: directory.Modules(modules, locale),
	}
}

func requireCommandsHost(r *web.Request) *web.Response {
	if devEnvironment(r) || kit.SeoHostOf(r.Hostname()) == kit.SeoCommands {
		return nil
	}
	target := kit.SeoOrigin[kit.SeoCommands] + r.URL.EscapedPath()
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	return redirectTo(target)
}

func commands(r *web.Request) *web.Response {
	svc := services.From(r.Context())
	if early := requireCommandsHost(r); early != nil {
		return early
	}
	e := edge{ttl: commandsTTL, needsRoot: true}
	raw := r.PathValue("channel")
	parsed := parseSegment(raw)
	if parsed.login != "" && !slices.Contains([]string{parsed.login, "@" + parsed.login, parsed.id}, raw) {
		return redirectTo("/user/" + parsed.login + searchOfRaw(r))
	}
	channel, early := resolveChannel(r, svc, parsed, e)
	if early != nil {
		return early
	}
	locale := middleware.RequestLocale(r)
	translate := func(key string) string { return svc.Catalog.Translate(locale, key, nil) }
	view := directory.Locale{Code: string(locale), T: translate}
	var (
		page    commandsDirectory
		visible *bool
	)
	parallel(
		func() { page = readDirectory(r.Context(), svc, channel, view) },
		func() { visible = readVisibility(r.Context(), svc, channel.userID, services.PageCommands) },
	)
	if isFalse(visible) {
		return notFound(r, e, edgeHidden)
	}
	e.outcome = pageOutcome(page.Degraded, visible)
	builder := cmBuilder{r: r}
	head.Merge(r, builder.head(page.ChannelName))
	return e.apply(r, web.View(commandsPage, builder.view(page)))
}

func searchOfRaw(r *web.Request) string {
	if r.URL.RawQuery == "" {
		return ""
	}
	return "?" + r.URL.RawQuery
}
