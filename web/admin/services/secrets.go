// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package services

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/task"

	pkgdb "ItsBagelBot/pkg/db"
)

const (
	dopplerBase        = "https://api.doppler.com"
	dopplerSecretsPath = "/v3/configs/config/secrets"
	accountHost        = "10.0.%"
	accountTLS         = "REQUIRE X509"
	passwordLength     = 40
	passwordAlphabet   = "useandom-26T198340PX75pxJACKVERYMINDBUSHWOLF_GQZbfghjklqvwyzrict"
	rotationSuffixLen  = 8
)

type SecretService string

type secretDef struct {
	id     SecretService
	label  string
	prefix string
}

var secretDefs = []secretDef{
	{"users", "Users", "users_svc"},
	{"commands", "Commands", "commands_svc"},
	{"modules", "Modules", "modules_svc"},
	{"transactions", "Transactions", "transactions_svc"},
	{"notifications", "Notifications", "notifications_svc"},
}

type formatRule struct {
	pattern *regexp.Regexp
	message string
}

var (
	dbUserRule = formatRule{
		regexp.MustCompile(`^[A-Za-z0-9_]{3,32}$`),
		"database user must be 3-32 characters of letters, numbers, or underscore",
	}
	dbPasswordRule = formatRule{
		regexp.MustCompile(`(?s)^.{32,128}$`),
		"password must be 32-128 characters",
	}
	dbSchemaRule = formatRule{
		regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`),
		"DB_SCHEMA must be a configured SQL identifier of 1-64 letters, numbers, or underscores",
	}
	passwordClasses = []*regexp.Regexp{
		regexp.MustCompile(`[A-Z]`), regexp.MustCompile(`[a-z]`), regexp.MustCompile(`[0-9]`), regexp.MustCompile(`[^A-Za-z0-9]`),
	}
)

func (r formatRule) check(value string) error {
	if !r.pattern.MatchString(value) {
		return errors.New(r.message)
	}
	return nil
}

type DBCredential struct {
	User string
	Pass string
}

type CredentialStatus struct {
	ID                 SecretService `json:"id"`
	Label              string        `json:"label"`
	Project            string        `json:"project"`
	Config             string        `json:"config"`
	Schema             string        `json:"schema"`
	ExpectedUserPrefix string        `json:"expectedUserPrefix"`
	DBUser             string        `json:"dbUser"`
	AutoMigrate        string        `json:"autoMigrate"`
	CanReadDoppler     bool          `json:"canReadDoppler"`
	TokenSource        string        `json:"tokenSource"`
}

func SecretServiceCount() int { return len(secretDefs) }

func ParseSecretService(raw string) (SecretService, bool) {
	i := slices.IndexFunc(secretDefs, func(d secretDef) bool { return string(d.id) == raw })
	if i < 0 {
		return "", false
	}
	return secretDefs[i].id, true
}

func defOf(id SecretService) secretDef {
	return secretDefs[slices.IndexFunc(secretDefs, func(d secretDef) bool { return d.id == id })]
}

var dopplerHTTP = httpclient.BaseURL(dopplerBase).AcceptJSON()

type dopplerSecretsReply struct {
	Secrets map[string]any `json:"secrets"`
}

func (s *Services) dopplerToken(def secretDef) string {
	return s.Config.DopplerToken(string(def.id))
}

func (s *Services) dopplerSend(ctx context.Context, def secretDef, method string, body any) (*httpclient.Response, error) {
	token := s.dopplerToken(def)
	if token == "" {
		return nil, errors.New("no Doppler token configured for this service")
	}
	client := dopplerHTTP.Token(token)
	if body == nil {
		client = client.Query(url.Values{"project": {string(def.id)}, "config": {"prd"}})
	} else {
		client = client.JSON(body)
	}
	res, err := client.Send(ctx, method, dopplerSecretsPath)
	if err != nil {
		return nil, err
	}
	if !res.Successful() {
		return nil, fmt.Errorf("Doppler request failed (%d)", res.Status)
	}
	return res, nil
}

func secretText(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case map[string]any:
		for _, key := range []string{"computed", "raw"} {
			if text := v[key]; text != nil {
				return fmt.Sprint(text)
			}
		}
	}
	return ""
}

func (s *Services) dopplerSecrets(ctx context.Context, def secretDef) (map[string]string, error) {
	res, err := s.dopplerSend(ctx, def, "GET", nil)
	if err != nil {
		return nil, err
	}
	reply, err := res.JSON[dopplerSecretsReply]()
	if err != nil {
		return nil, err
	}
	secrets := make(map[string]string, len(reply.Secrets))
	for key, value := range reply.Secrets {
		secrets[key] = secretText(value)
	}
	return secrets, nil
}

func (s *Services) updateDoppler(ctx context.Context, def secretDef, cred DBCredential) error {
	body := map[string]any{
		"project": string(def.id),
		"config":  "prd",
		"secrets": map[string]string{"DB_USER": cred.User, "DB_PASS": cred.Pass},
	}
	_, err := s.dopplerSend(ctx, def, "POST", body)
	return err
}

func (s *Services) credentialStatus(ctx context.Context, def secretDef) (CredentialStatus, error) {
	status := CredentialStatus{
		ID:                 def.id,
		Label:              def.label,
		Project:            string(def.id),
		Config:             "prd",
		ExpectedUserPrefix: def.prefix,
		TokenSource:        "missing",
	}
	if s.dopplerToken(def) != "" {
		status.TokenSource = "scoped"
	}
	secrets, err := s.dopplerSecrets(ctx, def)
	if err != nil {
		return status, nil
	}
	status.Schema, status.DBUser, status.AutoMigrate = secrets["DB_SCHEMA"], secrets["DB_USER"], secrets["DB_AUTO_MIGRATE"]
	status.CanReadDoppler = true
	return status, nil
}

func (s *Services) CredentialStatuses(ctx context.Context) ([]CredentialStatus, error) {
	return task.Map(ctx, secretDefs, len(secretDefs), s.credentialStatus)
}

func generatePassword() (string, error) {
	for {
		raw := make([]byte, passwordLength)
		if _, err := rand.Read(raw); err != nil {
			return "", err
		}
		for i, b := range raw {
			raw[i] = passwordAlphabet[b&63]
		}
		if password := string(raw); hasAllClasses(password) {
			return password, nil
		}
	}
}

func hasAllClasses(password string) bool {
	return !slices.ContainsFunc(passwordClasses, func(class *regexp.Regexp) bool { return !class.MatchString(password) })
}

func accountSQL(user string) (string, error) {
	if err := dbUserRule.check(user); err != nil {
		return "", err
	}
	return "'" + user + "'@'" + accountHost + "'", nil
}

func (s *Services) assertManageable(user string, def secretDef) error {
	if err := dbUserRule.check(user); err != nil {
		return err
	}
	if user == s.Config.DBAdmin.User {
		return errors.New("refusing to manage the admin database user")
	}
	if !strings.HasPrefix(user, def.prefix) {
		return fmt.Errorf("user must start with %s", def.prefix)
	}
	return nil
}

func (s *Services) configuredSchema(ctx context.Context, def secretDef) (string, error) {
	secrets, err := s.dopplerSecrets(ctx, def)
	if err != nil {
		return "", err
	}
	if err := dbSchemaRule.check(secrets["DB_SCHEMA"]); err != nil {
		return "", err
	}
	if strings.TrimSpace(secrets["DB_CLIENT_CERT"]) == "" || strings.TrimSpace(secrets["DB_CLIENT_KEY"]) == "" {
		return "", fmt.Errorf("%s has no DB_CLIENT_CERT/DB_CLIENT_KEY in Doppler (%s/prd); the new account would %s and lock the service out. Issue its client certificate first.", def.id, def.id, accountTLS)
	}
	return secrets["DB_SCHEMA"], nil
}

func (s *Services) openAdmin() (*sql.DB, error) {
	cfg := s.Config.DBAdmin
	if (cfg.ClientCert == "") != (cfg.ClientKey == "") {
		return nil, errors.New("DB_ADMIN_CLIENT_CERT and DB_ADMIN_CLIENT_KEY must be set together")
	}
	if slices.Contains([]string{cfg.Host, cfg.User, cfg.Password}, "") {
		return nil, errors.New("DB admin credential is not configured")
	}
	if cfg.CACert == "" {
		return nil, errors.New("DB admin CA certificate is not configured")
	}
	return pkgdb.OpenAdmin(pkgdb.AdminConfig{
		Address:    net.JoinHostPort(cfg.Host, cfg.Port),
		Username:   cfg.User,
		Password:   cfg.Password,
		CACert:     cfg.CACert,
		ClientCert: cfg.ClientCert,
		ClientKey:  cfg.ClientKey,
	})
}

func (s *Services) withAdmin(run func(*sql.DB) error) error {
	admin, err := s.openAdmin()
	if err != nil {
		return err
	}
	defer admin.Close()
	return run(admin)
}

func grantSchemaSQL(ctx context.Context, admin *sql.DB, schema string) (string, error) {
	var partialRevokes int
	if err := admin.QueryRowContext(ctx, "SELECT @@GLOBAL.partial_revokes AS partialRevokes").Scan(&partialRevokes); err != nil {
		return "", err
	}
	switch partialRevokes {
	case 1:
		return "`" + schema + "`", nil
	case 0:
		return "`" + strings.ReplaceAll(schema, "_", `\_`) + "`", nil
	}
	return "", errors.New("could not determine MySQL schema grant semantics")
}

type statement struct {
	query string
	args  []any
}

func execAll(ctx context.Context, admin *sql.DB, statements []statement) error {
	for _, stmt := range statements {
		if _, err := admin.ExecContext(ctx, stmt.query, stmt.args...); err != nil {
			return err
		}
	}
	return nil
}

func (s *Services) provisionUser(ctx context.Context, cred DBCredential, schema string) error {
	account, err := accountSQL(cred.User)
	if err != nil {
		return err
	}
	return s.withAdmin(func(admin *sql.DB) error {
		grantSchema, err := grantSchemaSQL(ctx, admin, schema)
		if err != nil {
			return err
		}
		return execAll(ctx, admin, []statement{
			{"CREATE USER IF NOT EXISTS " + account + " IDENTIFIED BY ? " + accountTLS, []any{cred.Pass}},
			{"ALTER USER " + account + " IDENTIFIED BY ? " + accountTLS, []any{cred.Pass}},
			{"REVOKE ALL PRIVILEGES, GRANT OPTION FROM " + account, nil},
			{"GRANT SELECT, INSERT, UPDATE, DELETE ON " + grantSchema + ".* TO " + account, nil},
		})
	})
}

func (s *Services) applyCredential(ctx context.Context, def secretDef, cred DBCredential) (string, error) {
	schema, err := s.configuredSchema(ctx, def)
	if err != nil {
		return "", err
	}
	if err := s.provisionUser(ctx, cred, schema); err != nil {
		return "", err
	}
	return cred.User, s.updateDoppler(ctx, def, cred)
}

func (s *Services) RotateCredential(ctx context.Context, id SecretService) (string, error) {
	def := defOf(id)
	password, err := generatePassword()
	if err != nil {
		return "", err
	}
	suffix := strconv.FormatInt(time.Now().UnixMilli(), 36)
	suffix = suffix[max(0, len(suffix)-rotationSuffixLen):]
	return s.applyCredential(ctx, def, DBCredential{User: def.prefix + "_r" + suffix, Pass: password})
}

func (s *Services) SetCredential(ctx context.Context, id SecretService, cred DBCredential) (string, error) {
	def := defOf(id)
	if err := s.assertManageable(cred.User, def); err != nil {
		return "", err
	}
	if err := dbPasswordRule.check(cred.Pass); err != nil {
		return "", err
	}
	return s.applyCredential(ctx, def, cred)
}

func (s *Services) RevokeCredential(ctx context.Context, id SecretService, user string) (string, error) {
	if err := s.assertManageable(user, defOf(id)); err != nil {
		return "", err
	}
	account, err := accountSQL(user)
	if err != nil {
		return "", err
	}
	err = s.withAdmin(func(admin *sql.DB) error {
		return execAll(ctx, admin, []statement{
			{"REVOKE ALL PRIVILEGES, GRANT OPTION FROM " + account, nil},
			{"DROP USER IF EXISTS " + account, nil},
		})
	})
	return user, err
}
