// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package k8s

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

const (
	traefikAPIVersion       = "traefik.io/v1alpha1"
	ingressAPIVersion       = "networking.k8s.io/v1"
	routeKindIngressRoute   = "IngressRoute"
	routeKindTraefikService = "TraefikService"
	serversSchemeAnnotation = "traefik.ingress.kubernetes.io/service.serversscheme"
)

type routeObjectKey struct {
	apiVersion string
	kind       string
}

type routeBackendKey struct {
	namespace string
	route     string
	service   string
}

var upstreamTLSIncapable = map[routeBackendKey]string{
	{namespace: "flux-system", route: "webhook-receiver", service: "webhook-receiver"}: "notification-controller (flux v2.8.8 / controller v1.8.4) " +
		"exposes no TLS flags on --receiverAddr or anywhere else, so the receiver cannot serve HTTPS. " +
		"Closing this needs a TLS-terminating sidecar patched into a Flux bootstrap-managed Deployment. " +
		"Remove this entry the moment upstream gains TLS support or that sidecar lands.",
}

type routeHeader struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
}

type routeDoc struct {
	Kind     string `yaml:"kind"`
	Metadata struct {
		Name        string            `yaml:"name"`
		Namespace   string            `yaml:"namespace"`
		Annotations map[string]string `yaml:"annotations"`
	} `yaml:"metadata"`
	Spec struct {
		IngressClassName string `yaml:"ingressClassName"`
		Routes           []struct {
			Services []*routeService `yaml:"services"`
		} `yaml:"routes"`
		Weighted *struct {
			Services []*routeService `yaml:"services"`
		} `yaml:"weighted"`
		Mirroring *routeMirroring `yaml:"mirroring"`
	} `yaml:"spec"`
}

func (d routeDoc) name() string      { return cmp.Or(d.Metadata.Name, "<unnamed>") }
func (d routeDoc) namespace() string { return cmp.Or(d.Metadata.Namespace, "<no-namespace>") }

type routeService struct {
	Kind   string `yaml:"kind"`
	Name   string `yaml:"name"`
	Port   any    `yaml:"port"`
	Scheme string `yaml:"scheme"`
}

type routeMirroring struct {
	Kind    string          `yaml:"kind"`
	Name    string          `yaml:"name"`
	Port    any             `yaml:"port"`
	Scheme  string          `yaml:"scheme"`
	Mirrors []*routeService `yaml:"mirrors"`
}

type routeReport struct {
	seenAny     bool
	parseErrors []string
	exempted    []string
	failures    []string
}

type routeHandler func(path string, doc routeDoc, report *routeReport)

var routeHandlers = map[routeObjectKey]routeHandler{
	{traefikAPIVersion, routeKindIngressRoute}:   checkIngressRoute,
	{traefikAPIVersion, routeKindTraefikService}: checkTraefikService,
	{traefikAPIVersion, "IngressRouteTCP"}:       checkStreamRoute,
	{traefikAPIVersion, "IngressRouteUDP"}:       checkStreamRoute,
	{ingressAPIVersion, "Ingress"}:               checkIngress,
}

func TestRouteSchemes(t *testing.T) {
	report, err := checkRouteSchemes("..")
	require.NoError(t, err)
	require.True(t, report.seenAny, "no manifests found under deploy/")
	for _, entry := range report.exempted {
		t.Logf("exempted route: %s", entry)
	}
	assert.Empty(t, report.parseErrors)
	assert.Empty(t, report.failures)
}

func TestRouteSchemesContract(t *testing.T) {
	tests := []struct {
		name           string
		missingRoot    bool
		files          map[string]string
		wantErr        bool
		wantSeen       bool
		wantParseCount int
		wantExempted   []string
		wantFailures   []string
	}{
		{name: "missing root fails", missingRoot: true, wantErr: true},
		{name: "empty directory fails", files: map[string]string{}, wantSeen: false},
		{
			name: "non-manifest yaml only fails as missing",
			files: map[string]string{
				"comments.yml": "# comment only\n",
				"values.yaml":  "replicaCount: 2\n",
				"list.yaml":    "- one\n- two\n",
				"null.yaml":    "---\nnull\n",
			},
			wantSeen: false,
		},
		{
			name: "nested yml and yaml multi-doc pass",
			files: map[string]string{
				"sub/a.yml": "---\nnull\n---\n- ignored\n" +
					"---\n{apiVersion: v1, kind: ConfigMap, metadata: {name: cfg}}\n" +
					"---\n{apiVersion: traefik.io/v1alpha1, kind: IngressRoute, metadata: {name: ok-route, namespace: app},\n" +
					"  spec: {routes: [{services: [{name: svc, port: 443, scheme: https}, {name: api@internal, kind: TraefikService}]}]}}\n",
				"sub/b.yaml": "{apiVersion: networking.k8s.io/v1, kind: Ingress, metadata: {name: ok-ingress, namespace: app,\n" +
					"  annotations: {traefik.ingress.kubernetes.io/service.serversscheme: https}}, spec: {ingressClassName: traefik}}\n",
			},
			wantSeen: true,
		},
		{
			name: "parse error in yml fails closed",
			files: map[string]string{
				"good.yaml": "{apiVersion: v1, kind: ConfigMap, metadata: {name: cfg}}\n",
				"bad.yml":   "apiVersion: v1\nkind: ConfigMap\n---\nspec: [unclosed\n",
			},
			wantSeen:       true,
			wantParseCount: 1,
		},
		{
			name: "wrong field type on route fails closed",
			files: map[string]string{
				"bad.yaml": `{apiVersion: traefik.io/v1alpha1, kind: IngressRoute, metadata: {name: bad-spec, namespace: app}, spec: "not-a-map"}` + "\n",
			},
			wantSeen:       true,
			wantParseCount: 1,
		},
		{
			name: "ingressroute checks every multi-doc service and scheme",
			files: map[string]string{
				"routes.yaml": "{apiVersion: v1, kind: ConfigMap, metadata: {name: cfg}}\n" +
					"---\n{apiVersion: traefik.io/v1alpha1, kind: IngressRoute, metadata: {name: ok-route, namespace: app},\n" +
					"  spec: {routes: [{services: [{name: good, port: 443, scheme: https}, {name: delegated, kind: TraefikService}, null]}]}}\n" +
					"---\n{apiVersion: traefik.io/v1alpha1, kind: IngressRoute, spec: {routes: [{services: [\n" +
					"  {name: omitted, port: web}, {name: plain, port: 80, scheme: http},\n" +
					"  {name: h2c-svc, port: 8080, scheme: h2c}, {name: upper, port: 443, scheme: HTTPS}]}]}}\n",
			},
			wantSeen: true,
			wantFailures: []string{
				`IngressRoute <no-namespace>/<unnamed> -> service "omitted" port web scheme="http"`,
				`IngressRoute <no-namespace>/<unnamed> -> service "plain" port 80 scheme="http"`,
				`IngressRoute <no-namespace>/<unnamed> -> service "h2c-svc" port 8080 scheme="h2c"`,
				`IngressRoute <no-namespace>/<unnamed> -> service "upper" port 443 scheme="HTTPS"`,
			},
		},
		{
			name: "single exact exception applies only to matching ingressroute",
			files: map[string]string{
				"routes.yaml": "{apiVersion: traefik.io/v1alpha1, kind: IngressRoute, metadata: {name: webhook-receiver, namespace: flux-system},\n" +
					"  spec: {routes: [{services: [{name: webhook-receiver, port: 80}, {name: other-svc, port: 80}]}]}}\n" +
					"---\n{apiVersion: traefik.io/v1alpha1, kind: IngressRoute, metadata: {name: webhook-receiver, namespace: other-ns},\n" +
					"  spec: {routes: [{services: [{name: webhook-receiver, port: 80}]}]}}\n" +
					"---\n{apiVersion: traefik.io/v1alpha1, kind: IngressRoute, metadata: {name: other-route, namespace: flux-system},\n" +
					"  spec: {routes: [{services: [{name: webhook-receiver, port: 80}]}]}}\n" +
					"---\n{apiVersion: traefik.io/v1alpha1, kind: TraefikService, metadata: {name: webhook-receiver, namespace: flux-system},\n" +
					"  spec: {weighted: {services: [{name: webhook-receiver, port: 80}]}}}\n" +
					"---\n{apiVersion: networking.k8s.io/v1, kind: Ingress, metadata: {name: webhook-receiver, namespace: flux-system}, spec: {}}\n",
			},
			wantSeen: true,
			wantExempted: []string{
				`flux-system/webhook-receiver -> "webhook-receiver": notification-controller`,
			},
			wantFailures: []string{
				`IngressRoute flux-system/webhook-receiver -> service "other-svc" port 80 scheme="http"`,
				`IngressRoute other-ns/webhook-receiver -> service "webhook-receiver" port 80 scheme="http"`,
				`IngressRoute flux-system/other-route -> service "webhook-receiver" port 80 scheme="http"`,
				`TraefikService flux-system/webhook-receiver -> service "webhook-receiver" port 80 scheme="http"`,
				`Ingress flux-system/webhook-receiver (class=traefik(default)) missing`,
			},
		},
		{
			name: "exempted route with https passes without exemption",
			files: map[string]string{
				"route.yaml": "{apiVersion: traefik.io/v1alpha1, kind: IngressRoute, metadata: {name: webhook-receiver, namespace: flux-system},\n" +
					"  spec: {routes: [{services: [{name: webhook-receiver, port: 443, scheme: https}]}]}}\n",
			},
			wantSeen: true,
		},
		{
			name: "traefikservice weighted and mirroring variants",
			files: map[string]string{
				"services.yaml": "{apiVersion: traefik.io/v1alpha1, kind: TraefikService, metadata: {name: weighted-svc, namespace: app},\n" +
					"  spec: {weighted: {services: [{name: good, port: 443, scheme: https}, {name: nested, kind: TraefikService},\n" +
					"    {name: omitted, port: 80}, {name: plain, port: 80, scheme: http}]}}}\n" +
					"---\n{apiVersion: traefik.io/v1alpha1, kind: TraefikService, metadata: {name: mirror-svc, namespace: app},\n" +
					"  spec: {mirroring: {name: primary, port: 80, mirrors: [{name: good-mirror, port: 443, scheme: https},\n" +
					"    {name: ref-mirror, kind: TraefikService}, {name: bad-mirror, port: 80, scheme: http}]}}}\n" +
					"---\n{apiVersion: traefik.io/v1alpha1, kind: TraefikService, metadata: {name: mirror-ref-ok, namespace: app},\n" +
					"  spec: {mirroring: {name: upstream-ts, kind: TraefikService, mirrors: [{name: ok-mirror, port: 443, scheme: https}]}}}\n" +
					"---\n{apiVersion: traefik.io/v1alpha1, kind: TraefikService, metadata: {name: mirror-empty, namespace: app}, spec: {mirroring: {}}}\n",
			},
			wantSeen: true,
			wantFailures: []string{
				`TraefikService app/weighted-svc -> service "omitted" port 80 scheme="http"`,
				`TraefikService app/weighted-svc -> service "plain" port 80 scheme="http"`,
				`TraefikService app/mirror-svc -> service "primary" port 80 scheme="http"`,
				`TraefikService app/mirror-svc -> service "bad-mirror" port 80 scheme="http"`,
				`TraefikService app/mirror-empty -> service "" port <nil> scheme="http"`,
			},
		},
		{
			name: "forbidden passthrough stream routes fail closed",
			files: map[string]string{
				"stream.yaml": "{apiVersion: traefik.io/v1alpha1, kind: IngressRouteTCP, metadata: {name: tcp-passthrough, namespace: app},\n" +
					"  spec: {tls: {passthrough: true}, routes: [{match: 'HostSNI(`example.com`)', services: [{name: backend, port: 443}]}]}}\n" +
					"---\n{apiVersion: traefik.io/v1alpha1, kind: IngressRouteUDP, metadata: {name: udp-route, namespace: app},\n" +
					"  spec: {routes: [{services: [{name: backend, port: 5353}]}]}}\n",
			},
			wantSeen: true,
			wantFailures: []string{
				`IngressRouteTCP app/tcp-passthrough is not modeled by this checker`,
				`IngressRouteUDP app/udp-route is not modeled by this checker`,
			},
		},
		{
			name: "ingress class and annotation variants",
			files: map[string]string{
				"ingress.yaml": "{apiVersion: networking.k8s.io/v1, kind: Ingress, metadata: {name: default-missing, namespace: app}, spec: {}}\n" +
					"---\n{apiVersion: networking.k8s.io/v1, kind: Ingress, metadata: {name: empty-http, namespace: app,\n" +
					"  annotations: {traefik.ingress.kubernetes.io/service.serversscheme: http}}, spec: {ingressClassName: \"\"}}\n" +
					"---\n{apiVersion: networking.k8s.io/v1, kind: Ingress, metadata: {name: traefik-upper, namespace: app,\n" +
					"  annotations: {traefik.ingress.kubernetes.io/service.serversscheme: HTTPS}}, spec: {ingressClassName: traefik}}\n" +
					"---\n{apiVersion: networking.k8s.io/v1, kind: Ingress, metadata: {name: traefik-ok, namespace: app,\n" +
					"  annotations: {traefik.ingress.kubernetes.io/service.serversscheme: https}}, spec: {ingressClassName: traefik}}\n" +
					"---\n{apiVersion: networking.k8s.io/v1, kind: Ingress, metadata: {name: default-ok, namespace: app,\n" +
					"  annotations: {traefik.ingress.kubernetes.io/service.serversscheme: https}}, spec: {}}\n" +
					"---\n{apiVersion: networking.k8s.io/v1, kind: Ingress, metadata: {name: tailscale-skip, namespace: app},\n" +
					"  spec: {ingressClassName: tailscale}}\n" +
					"---\n{apiVersion: networking.k8s.io/v1, kind: Ingress, metadata: {name: nginx-skip, namespace: app},\n" +
					"  spec: {ingressClassName: nginx}}\n",
			},
			wantSeen: true,
			wantFailures: []string{
				`Ingress app/default-missing (class=traefik(default)) missing`,
				`Ingress app/empty-http (class=traefik(default)) missing`,
				`Ingress app/traefik-upper (class=traefik) missing`,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if tc.missingRoot {
				root = filepath.Join(root, "missing")
			} else {
				writeRouteFixtures(t, root, tc.files)
			}

			report, err := checkRouteSchemes(root)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantSeen, report.seenAny)
			assert.Len(t, report.parseErrors, tc.wantParseCount, "parse errors: %v", report.parseErrors)
			assertContainsEntries(t, report.exempted, tc.wantExempted)
			assertContainsEntries(t, report.failures, tc.wantFailures)
		})
	}
}

func checkRouteSchemes(root string) (routeReport, error) {
	var report routeReport
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if path == root {
				return err
			}
			report.seenAny = true
			report.parseErrors = append(report.parseErrors, fmt.Sprintf("%s: %v", path, err))
			return nil
		}
		if isRouteYAMLFile(d) {
			checkRouteFile(path, &report)
		}
		return nil
	})
	return report, err
}

func isRouteYAMLFile(d fs.DirEntry) bool {
	if d.IsDir() {
		return false
	}
	ext := filepath.Ext(d.Name())
	return ext == ".yaml" || ext == ".yml"
}

func checkRouteFile(path string, report *routeReport) {
	f, err := os.Open(path)
	if err != nil {
		report.seenAny = true
		report.parseErrors = append(report.parseErrors, fmt.Sprintf("%s: %v", path, err))
		return
	}
	defer f.Close()

	dec := yaml.NewDecoder(f)
	for {
		var node yaml.Node
		err := dec.Decode(&node)
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			report.seenAny = true
			report.parseErrors = append(report.parseErrors, fmt.Sprintf("%s: YAML parse error: %v", path, err))
			return
		}
		checkRouteNode(path, &node, report)
	}
}

func checkRouteNode(path string, node *yaml.Node, report *routeReport) {
	if node.Kind != yaml.DocumentNode || len(node.Content) == 0 || node.Content[0].Kind != yaml.MappingNode {
		return
	}
	var header routeHeader
	if err := node.Decode(&header); err != nil {
		report.seenAny = true
		report.parseErrors = append(report.parseErrors, fmt.Sprintf("%s: YAML parse error: %v", path, err))
		return
	}
	if header.Kind == "" {
		return
	}
	report.seenAny = true
	handler := routeHandlers[routeObjectKey{apiVersion: header.APIVersion, kind: header.Kind}]
	if handler == nil {
		return
	}
	var doc routeDoc
	if err := node.Decode(&doc); err != nil {
		report.parseErrors = append(report.parseErrors, fmt.Sprintf("%s: YAML parse error: %v", path, err))
		return
	}
	handler(path, doc, report)
}

func checkIngressRoute(path string, doc routeDoc, report *routeReport) {
	for _, route := range doc.Spec.Routes {
		checkRouteServices(path, doc, route.Services, report)
	}
}

func checkTraefikService(path string, doc routeDoc, report *routeReport) {
	if doc.Spec.Weighted != nil {
		checkRouteServices(path, doc, doc.Spec.Weighted.Services, report)
	}
	if m := doc.Spec.Mirroring; m != nil {
		checkRouteService(path, doc, &routeService{Kind: m.Kind, Name: m.Name, Port: m.Port, Scheme: m.Scheme}, report)
		checkRouteServices(path, doc, m.Mirrors, report)
	}
}

func checkStreamRoute(path string, doc routeDoc, report *routeReport) {
	report.failures = append(report.failures, fmt.Sprintf(
		"%s: %s %s/%s is not modeled by this checker (no http-style backend scheme for TCP/UDP); failing closed",
		path, doc.Kind, doc.namespace(), doc.name(),
	))
}

func checkIngress(path string, doc routeDoc, report *routeReport) {
	class := doc.Spec.IngressClassName
	if class != "" && class != "traefik" {
		return
	}
	if doc.Metadata.Annotations[serversSchemeAnnotation] == "https" {
		return
	}
	report.failures = append(report.failures, fmt.Sprintf(
		"%s: Ingress %s/%s (class=%s) missing '%s: https' annotation",
		path, doc.namespace(), doc.name(), cmp.Or(class, "traefik(default)"), serversSchemeAnnotation,
	))
}

func checkRouteServices(path string, doc routeDoc, services []*routeService, report *routeReport) {
	for _, svc := range services {
		checkRouteService(path, doc, svc, report)
	}
}

func checkRouteService(path string, doc routeDoc, svc *routeService, report *routeReport) {
	if svc == nil || svc.Kind == routeKindTraefikService || svc.Scheme == "https" {
		return
	}
	if doc.Kind == routeKindIngressRoute {
		key := routeBackendKey{namespace: doc.namespace(), route: doc.name(), service: svc.Name}
		if reason, ok := upstreamTLSIncapable[key]; ok {
			report.exempted = append(report.exempted, fmt.Sprintf("%s/%s -> %q: %s", key.namespace, key.route, key.service, reason))
			return
		}
	}
	report.failures = append(report.failures, fmt.Sprintf(
		"%s: %s %s/%s -> service %q port %v scheme=%q (must be scheme: https)",
		path, doc.Kind, doc.namespace(), doc.name(), svc.Name, svc.Port, cmp.Or(svc.Scheme, "http"),
	))
}

func writeRouteFixtures(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		target := filepath.Join(dir, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(target), 0o755))
		require.NoError(t, os.WriteFile(target, []byte(content), 0o600))
	}
}

func assertContainsEntries(t *testing.T, got, want []string) {
	t.Helper()
	require.Len(t, got, len(want), "got entries: %v", got)
	for i := range want {
		assert.Contains(t, got[i], want[i])
	}
}
