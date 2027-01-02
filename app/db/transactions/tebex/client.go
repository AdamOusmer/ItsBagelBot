// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package tebex

import (
	"ItsBagelBot/internal/domain/validate"
	"ItsBagelBot/internal/utils"
	"ItsBagelBot/pkg/codec"
	"ItsBagelBot/pkg/monitor"
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const DefaultBaseURL = "https://headless.tebex.io"

type Config struct {
	WebhookSecret  string
	WebstoreToken  string
	PrivateKey     string
	PackageID      int
	TrialPackageID int
	PackageType    string
	CompleteURL    string
	CancelURL      string
	BaseURL        string
	HTTPClient     *http.Client
}

type Client struct {
	cfg Config
}

type Basket struct {
	Ident       string
	CheckoutURL string
}

type basketData struct {
	Data struct {
		Ident string      `json:"ident"`
		Links basketLinks `json:"links"`
	} `json:"data"`
}

type basketLinks struct {
	Checkout string
}

type basketLink struct {
	Rel      string `json:"rel"`
	Name     string `json:"name"`
	Href     string `json:"href"`
	URL      string `json:"url"`
	Checkout string `json:"checkout"`
}

func (l basketLink) checkoutURL() string {
	if strings.EqualFold(l.Rel, "checkout") || strings.EqualFold(l.Name, "checkout") {
		return cmp.Or(l.Checkout, l.Href, l.URL)
	}
	return l.Checkout
}

func (l *basketLinks) UnmarshalJSON(data []byte) error {

	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		return nil
	}

	switch data[0] {
	case '{':
		var obj struct {
			Checkout string `json:"checkout"`
		}
		if err := codec.Unmarshal(data, &obj); err != nil {
			return err
		}
		l.Checkout = obj.Checkout
		return nil
	case '[':
		var links []basketLink
		if err := codec.Unmarshal(data, &links); err != nil {
			return err
		}
		for _, link := range links {
			l.Checkout = cmp.Or(l.Checkout, link.checkoutURL())
		}
		return nil
	case '"':
		var checkout string
		if err := codec.Unmarshal(data, &checkout); err != nil {
			return err
		}
		l.Checkout = checkout
		return nil
	default:
		return errors.New("unexpected basket links shape")
	}
}

func New(cfg Config) (*Client, error) {
	if cfg.WebstoreToken == "" {
		return nil, errors.New("tebex webstore token required")
	}
	if cfg.PackageID <= 0 {
		return nil, errors.New("tebex package id required")
	}
	if cfg.PackageType == "" {
		cfg.PackageType = "subscription"
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBaseURL
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = monitor.HTTPClient(10 * time.Second)
	}
	return &Client{cfg: cfg}, nil
}

type BasketSpec struct {
	UserID      uint64
	IPAddress   string
	GiftedByID  uint64
	PackageType string
	GiftMessage string
	Trial       bool
}

func (c *Client) OffersTrial() bool { return c.cfg.TrialPackageID > 0 }

func (c *Client) packageID(spec BasketSpec) int {
	if spec.Trial {
		return c.cfg.TrialPackageID
	}
	return c.cfg.PackageID
}

func (c *Client) basketPayload(spec BasketSpec) (map[string]any, error) {
	if err := validate.UserID(spec.UserID); err != nil {
		return nil, err
	}
	if spec.GiftedByID != 0 && c.cfg.WebhookSecret == "" {
		return nil, errors.New("missing gift signing secret")
	}
	create := map[string]any{
		"complete_url":           c.cfg.CompleteURL,
		"cancel_url":             c.cfg.CancelURL,
		"complete_auto_redirect": true,
		"custom":                 spec.Attribution(c.cfg.WebhookSecret),
	}
	if spec.IPAddress != "" && c.cfg.PrivateKey != "" {
		create["ip_address"] = spec.IPAddress
	}

	return create, nil
}

// Universal rejects top-level usernames and echoes custom Twitch IDs on payment webhooks.
func (c *Client) CreateBasket(ctx context.Context, spec BasketSpec) (Basket, error) {
	create, err := c.basketPayload(spec)
	if err != nil {
		return Basket{}, err
	}

	var created basketData
	createPath := fmt.Sprintf("/api/accounts/%s/baskets", url.PathEscape(c.cfg.WebstoreToken))
	if err := c.post(ctx, createPath, create, &created); err != nil {
		return Basket{}, fmt.Errorf("create basket: %w", err)
	}
	if created.Data.Ident == "" {
		return Basket{}, errors.New("create basket: response missing ident")
	}

	addPackage := map[string]any{
		"package_id": c.packageID(spec),
		"quantity":   1,
		"type":       cmp.Or(spec.PackageType, c.cfg.PackageType),
	}

	var updated basketData
	addPath := fmt.Sprintf("/api/baskets/%s/packages", url.PathEscape(created.Data.Ident))
	if err := c.post(ctx, addPath, addPackage, &updated); err != nil {
		return Basket{}, fmt.Errorf("add package: %w", err)
	}

	checkout := cmp.Or(strings.TrimSpace(updated.Data.Links.Checkout), strings.TrimSpace(created.Data.Links.Checkout))
	if checkout == "" {
		return Basket{}, errors.New("create basket: response missing checkout link")
	}
	return Basket{Ident: created.Data.Ident, CheckoutURL: checkout}, nil
}

func (c *Client) post(ctx context.Context, path string, payload any, out any) error {

	body, err := codec.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return errors.New("invalid basket request URL")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.cfg.PrivateKey != "" && strings.HasPrefix(path, "/api/accounts/") {
		req.SetBasicAuth(c.cfg.WebstoreToken, c.cfg.PrivateKey)
	}

	resp, err := c.cfg.HTTPClient.Do(req)
	if err != nil {
		return errors.New("basket request failed")
	}
	defer func() { _ = resp.Body.Close() }()
	return decodeBasketResponse(resp, out)
}

func decodeBasketResponse(resp *http.Response, out any) error {
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("tebex responded %d", resp.StatusCode)
	}

	data, err := utils.ReadCapped(resp.Body, 1<<20)
	if err != nil {
		return err
	}
	if err := codec.Unmarshal(data, out); err != nil {
		return errors.New("invalid basket response")
	}
	return nil
}
