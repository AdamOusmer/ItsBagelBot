// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json/v2"
	"errors"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"go.laravel.com/httpclient"

	"ItsBagelBot/internal/domain/rpc/deploy"
)

const (
	kubeAPI           = "https://kubernetes.default.svc"
	serviceAccountDir = "/var/run/secrets/kubernetes.io/serviceaccount"
	kustomizations    = "/apis/kustomize.toolkit.fluxcd.io/v1/namespaces/flux-system/kustomizations"
	imageRepo         = "adamousmer/itsbagelbot"
	mergePatchType    = "application/merge-patch+json"
	manifestTypes     = "application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.oci.image.manifest.v1+json"
)

type (
	tierName    string
	serviceName string
	kubePath    string
)

var serviceTiers = map[serviceName]tierName{
	"commands":          "db",
	"loyalty":           "db",
	"modules":           "db",
	"notifications":     "db",
	"projector":         "db",
	"transactions":      "db",
	"users":             "db",
	"gossip":            "app",
	"warp":              "app",
	"outgress":          "app",
	"sesame":            "app",
	"twitch-ingress":    "app",
	"console-dashboard": "app",
	"console-admin":     "app",
}

var kubeHTTP atomic.Pointer[httpclient.Client]

type condition struct {
	Type    string `json:"type"`
	Status  string `json:"status"`
	Reason  string `json:"reason"`
	Message string `json:"message"`
}

type kustomization struct {
	Metadata struct {
		Name            string `json:"name"`
		ResourceVersion string `json:"resourceVersion"`
	} `json:"metadata"`
	Spec struct {
		Suspend   bool             `json:"suspend"`
		Images    []map[string]any `json:"images"`
		DependsOn []struct {
			Name string `json:"name"`
		} `json:"dependsOn"`
	} `json:"spec"`
	Status struct {
		Conditions          []condition `json:"conditions"`
		LastAppliedRevision string      `json:"lastAppliedRevision"`
	} `json:"status"`
}

type kustomizationList struct {
	Items []kustomization `json:"items"`
}

type FluxTier struct {
	Name      string           `json:"name"`
	Ready     *bool            `json:"ready"`
	Reason    string           `json:"reason"`
	Message   string           `json:"message"`
	Revision  string           `json:"revision"`
	Suspended bool             `json:"suspended"`
	DependsOn []string         `json:"dependsOn"`
	Images    []map[string]any `json:"images"`
}

type FluxResult struct {
	Tiers     []FluxTier `json:"tiers"`
	Pinnable  []string   `json:"pinnable"`
	FluxError *string    `json:"fluxError"`
}

func pinnableServices() []string {
	names := make([]string, 0, len(serviceTiers))
	for name := range serviceTiers {
		if slices.Contains(deploy.ProtectedImages(), string(name)) {
			continue
		}
		names = append(names, string(name))
	}
	slices.Sort(names)
	return names
}

func kubeClient() (*httpclient.Client, error) {
	if client := kubeHTTP.Load(); client != nil {
		return client, nil
	}
	ca, err := os.ReadFile(serviceAccountDir + "/ca.crt")
	if err != nil {
		return nil, err
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(ca) {
		return nil, errors.New("kubernetes service account CA is not PEM")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{RootCAs: roots}
	client := httpclient.BaseURL(kubeAPI).Accept("application/json").Transport(transport)
	kubeHTTP.Store(client)
	return client, nil
}

func kubeSend(ctx context.Context, method string, path kubePath, patch any) (*httpclient.Response, error) {
	client, err := kubeClient()
	if err != nil {
		return nil, err
	}
	token, err := os.ReadFile(serviceAccountDir + "/token")
	if err != nil {
		return nil, err
	}
	client = client.Token(strings.TrimSpace(string(token)))
	if patch != nil {
		body, err := json.Marshal(patch)
		if err != nil {
			return nil, err
		}
		client = client.Body(body, mergePatchType)
	}
	res, err := client.Send(ctx, method, string(path))
	if err != nil {
		return nil, err
	}
	if !res.Successful() {
		return nil, statusErrorf(res.Status, "kube %s %s: %d", method, path, res.Status)
	}
	return res, nil
}

func kubeGet[T any](ctx context.Context, path kubePath) (T, error) {
	var zero T
	res, err := kubeSend(ctx, http.MethodGet, path, nil)
	if err != nil {
		return zero, err
	}
	return res.JSON[T]()
}

func tierPath(tier tierName) kubePath {
	return kubePath(kustomizations + "/" + url.PathEscape(string(tier)))
}

func kubePatch(ctx context.Context, tier tierName, patch map[string]any) error {
	_, err := kubeSend(ctx, http.MethodPatch, tierPath(tier), patch)
	return err
}

func tierOf(k kustomization) FluxTier {
	tier := FluxTier{
		Name:      k.Metadata.Name,
		Revision:  k.Status.LastAppliedRevision,
		Suspended: k.Spec.Suspend,
		DependsOn: []string{},
		Images:    append([]map[string]any{}, k.Spec.Images...),
	}
	for _, dependency := range k.Spec.DependsOn {
		tier.DependsOn = append(tier.DependsOn, dependency.Name)
	}
	if i := slices.IndexFunc(k.Status.Conditions, func(c condition) bool { return c.Type == "Ready" }); i >= 0 {
		ready := k.Status.Conditions[i]
		isReady := ready.Status == "True"
		tier.Ready, tier.Reason, tier.Message = &isReady, ready.Reason, ready.Message
	}
	return tier
}

func (s *Services) fluxTiers(ctx context.Context) ([]FluxTier, error) {
	list, err := kubeGet[kustomizationList](ctx, kustomizations)
	if err != nil {
		return nil, err
	}
	tiers := []FluxTier{}
	for _, k := range list.Items {
		if k.Metadata.Name != "flux-system" {
			tiers = append(tiers, tierOf(k))
		}
	}
	return tiers, nil
}

func (s *Services) ReadDeployFlux(ctx context.Context) FluxResult {
	tiers, err := s.fluxTiers(ctx)
	result := FluxResult{Tiers: tiers, Pinnable: pinnableServices()}
	if err != nil {
		message := err.Error()
		result.Tiers, result.FluxError = []FluxTier{}, &message
	}
	return result
}

func (s *Services) ReconcileTier(ctx context.Context, tier string) error {
	stamp := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	return kubePatch(ctx, tierName(tier), map[string]any{"metadata": map[string]any{"annotations": map[string]string{"reconcile.fluxcd.io/requestedAt": stamp}}})
}

func (s *Services) SuspendTier(ctx context.Context, tier string, suspend bool) error {
	return kubePatch(ctx, tierName(tier), map[string]any{"spec": map[string]any{"suspend": suspend}})
}

func editImages(ctx context.Context, tier tierName, edit func([]map[string]any) []map[string]any) error {
	current, err := kubeGet[kustomization](ctx, tierPath(tier))
	if err != nil {
		return err
	}
	return kubePatch(ctx, tier, map[string]any{
		"metadata": map[string]any{"resourceVersion": current.Metadata.ResourceVersion},
		"spec":     map[string]any{"images": edit(current.Spec.Images)},
	})
}

func tierFor(service serviceName) (tierName, error) {
	tier, known := serviceTiers[service]
	if !known {
		return "", statusErrorf(http.StatusBadRequest, "unknown service %s", service)
	}
	return tier, nil
}

func withoutImage(images []map[string]any, name string) []map[string]any {
	kept := []map[string]any{}
	for _, image := range images {
		if image["name"] != name {
			kept = append(kept, image)
		}
	}
	return kept
}

func (s *Services) PinImage(ctx context.Context, service, tag string) error {
	if slices.Contains(deploy.ProtectedImages(), service) {
		return statusErrorf(http.StatusBadRequest, "use the release workflow to pin %s", service)
	}
	tier, err := tierFor(serviceName(service))
	if err != nil {
		return err
	}
	digest, err := resolveDigest(ctx, serviceName(service), tag)
	if err != nil {
		return err
	}
	name := "ghcr.io/" + imageRepo + "/" + service
	pin := map[string]any{"name": name, "newTag": tag, "digest": digest}
	return editImages(ctx, tier, func(images []map[string]any) []map[string]any {
		return append(withoutImage(images, name), pin)
	})
}

func (s *Services) UnpinImage(ctx context.Context, service string) error {
	tier, err := tierFor(serviceName(service))
	if err != nil {
		return err
	}
	name := "ghcr.io/" + imageRepo + "/" + service
	return editImages(ctx, tier, func(images []map[string]any) []map[string]any {
		return withoutImage(images, name)
	})
}

func resolveDigest(ctx context.Context, service serviceName, tag string) (string, error) {
	repo := imageRepo + "/" + string(service)
	auth, err := httpclient.QueryParam("scope", "repository:"+repo+":pull").Get(ctx, "https://ghcr.io/token")
	if err != nil {
		return "", err
	}
	if !auth.Successful() {
		return "", statusErrorf(http.StatusBadGateway, "ghcr token for %s: %d", service, auth.Status)
	}
	minted, err := auth.JSON[struct {
		Token string `json:"token"`
	}]()
	if err != nil {
		return "", err
	}
	res, err := httpclient.Token(minted.Token).Header("Accept", manifestTypes).
		Head(ctx, "https://ghcr.io/v2/"+repo+"/manifests/"+url.PathEscape(tag))
	if err != nil {
		return "", err
	}
	if digest := res.Header.Get("Docker-Content-Digest"); res.Successful() && digest != "" {
		return digest, nil
	}
	return "", statusErrorf(http.StatusNotFound, "%s:%s is not in ghcr", service, tag)
}
