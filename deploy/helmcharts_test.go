// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package deploy

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

type helmChart struct {
	Kind     string `yaml:"kind"`
	Metadata struct {
		Name      string `yaml:"name"`
		Namespace string `yaml:"namespace"`
	} `yaml:"metadata"`
	Spec struct {
		Chart         string `yaml:"chart"`
		Repo          string `yaml:"repo"`
		Version       string `yaml:"version"`
		ValuesContent string `yaml:"valuesContent"`
	} `yaml:"spec"`
}

var exactVersion = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

func loadHelmCharts(t *testing.T) map[string]helmChart {
	t.Helper()
	charts := map[string]helmChart{}
	for _, path := range yamlFiles(t) {
		for _, doc := range decodeDocs(t, path) {
			if doc.Kind != "HelmChart" {
				continue
			}
			require.NotContains(t, charts, doc.Metadata.Name, "duplicate HelmChart in %s", path)
			charts[doc.Metadata.Name] = doc
		}
	}
	return charts
}

func isYAMLFile(d fs.DirEntry) bool {
	return filepath.Ext(d.Name()) == ".yaml" && d.Type().IsRegular()
}

func yamlFiles(t *testing.T) []string {
	t.Helper()
	var paths []string
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if isYAMLFile(d) {
			paths = append(paths, path)
		}
		return err
	})
	require.NoError(t, err)
	return paths
}

func decodeDocs(t *testing.T, path string) []helmChart {
	t.Helper()
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	var docs []helmChart
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	for {
		var doc helmChart
		err := dec.Decode(&doc)
		if err != nil {
			return docs
		}
		docs = append(docs, doc)
	}
}

// k3s's helm-controller re-reconciles every HelmChart object whenever the
// server restarts. Any chart in kube-system that git does not hold gets
// reverted to whatever stale spec the object carries.
func TestEveryHelmChartInUseIsTrackedInGit(t *testing.T) {
	charts := loadHelmCharts(t)

	names := make([]string, 0, len(charts))
	for name := range charts {
		names = append(names, name)
	}
	slices.Sort(names)
	require.Equal(t, []string{"falco", "newrelic-bundle", "tailscale-operator", "traefik"}, names)

	for name, c := range charts {
		require.Equal(t, "kube-system", c.Metadata.Namespace, name)
		require.NotEmpty(t, c.Spec.Chart, name)
		require.NotEmpty(t, c.Spec.Repo, name)
		require.Regexp(t, exactVersion, c.Spec.Version, "%s must pin an exact chart version", name)

		var values map[string]any
		require.NoError(t, yaml.Unmarshal([]byte(c.Spec.ValuesContent), &values), name)
		require.NotEmpty(t, values, name)
	}
}

func TestTailscaleOperatorIsPatchedRelease(t *testing.T) {
	c := loadHelmCharts(t)["tailscale-operator"]
	var major, minor, patch int
	_, err := fmt.Sscanf(c.Spec.Version, "%d.%d.%d", &major, &minor, &patch)
	require.NoError(t, err)
	require.Equal(t, 1, major)
	require.Equal(t, 104, minor)
	require.GreaterOrEqual(t, patch, 2, "1.104.2 carries the TS-2026-013 fix")
}

func TestNewRelicBundleKeepsControlPlaneToleration(t *testing.T) {
	c := loadHelmCharts(t)["newrelic-bundle"]
	require.Equal(t, 6, strings.Count(c.Spec.ValuesContent, "value: cp"),
		"controlplane, ksm, kubelet, kube-state-metrics, logging and prometheus-agent must tolerate the cp1 taint")
}

type relabelRule struct {
	Action       string   `yaml:"action"`
	Regex        string   `yaml:"regex"`
	SourceLabels []string `yaml:"source_labels"`
}

func newRelicMetricRules(t *testing.T) []relabelRule {
	t.Helper()
	var values struct {
		Agent struct {
			Config struct {
				RemoteWrite struct {
					Rules []relabelRule `yaml:"extra_write_relabel_configs"`
				} `yaml:"newrelic_remote_write"`
			} `yaml:"config"`
		} `yaml:"newrelic-prometheus-agent"`
	}
	c := loadHelmCharts(t)["newrelic-bundle"]
	require.NoError(t, yaml.Unmarshal([]byte(c.Spec.ValuesContent), &values))
	require.NotEmpty(t, values.Agent.Config.RemoteWrite.Rules)
	return values.Agent.Config.RemoteWrite.Rules
}

func shipsMetric(rules []relabelRule, labels map[string]string) bool {
	for _, rule := range rules {
		parts := make([]string, 0, len(rule.SourceLabels))
		for _, label := range rule.SourceLabels {
			parts = append(parts, labels[label])
		}
		matched := regexp.MustCompile("^(?:" + rule.Regex + ")$").MatchString(strings.Join(parts, ";"))
		if matched != (rule.Action == "keep") {
			return false
		}
	}
	return true
}

func TestNewRelicShipsOnlyChosenPrometheusMetrics(t *testing.T) {
	rules := newRelicMetricRules(t)
	for _, tc := range []struct {
		name   string
		labels map[string]string
		ships  bool
	}{
		{"scrape health", map[string]string{"__name__": "up"}, true},
		{"fleet message rate", map[string]string{"__name__": "gnatsd_varz_in_msgs"}, true},
		{"backlog on the leader", map[string]string{"__name__": "jetstream_consumer_num_pending", "is_consumer_leader": "true", "is_stream_leader": "false"}, true},
		{"backlog copy on a replica", map[string]string{"__name__": "jetstream_consumer_num_pending", "is_consumer_leader": "false", "is_stream_leader": "true"}, false},
		{"stream size on the leader", map[string]string{"__name__": "jetstream_stream_total_bytes", "is_stream_leader": "true"}, true},
		{"stream size copy on a replica", map[string]string{"__name__": "jetstream_stream_total_bytes", "is_stream_leader": "false"}, false},
		{"consumer sequence", map[string]string{"__name__": "jetstream_consumer_delivered_consumer_seq", "is_consumer_leader": "true"}, false},
		{"histogram bucket", map[string]string{"__name__": "traefik_service_request_duration_seconds_bucket"}, false},
		{"exporter runtime", map[string]string{"__name__": "go_gc_duration_seconds"}, false},
		{"new exporter metric", map[string]string{"__name__": "falco_events_total"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.ships, shipsMetric(rules, tc.labels))
		})
	}
}

type logRule struct {
	keep    bool
	key     string
	pattern *regexp.Regexp
}

type logFilter struct {
	match *regexp.Regexp
	rules []logRule
}

func newRelicLogFilters(t *testing.T) []logFilter {
	t.Helper()
	var values struct {
		Logging struct {
			FluentBit struct {
				Config struct {
					Filters string `yaml:"extraFilters"`
				} `yaml:"config"`
			} `yaml:"fluentBit"`
		} `yaml:"newrelic-logging"`
	}
	c := loadHelmCharts(t)["newrelic-bundle"]
	require.NoError(t, yaml.Unmarshal([]byte(c.Spec.ValuesContent), &values))
	var filters []logFilter
	for _, block := range strings.Split(values.Logging.FluentBit.Config.Filters, "[FILTER]") {
		if strings.Contains(block, "Match_Regex") {
			filters = append(filters, parseLogFilter(block))
		}
	}
	require.Len(t, filters, 3)
	return filters
}

func parseLogFilter(block string) logFilter {
	var filter logFilter
	for _, line := range strings.Split(block, "\n") {
		option, value, _ := strings.Cut(strings.TrimSpace(line), " ")
		value = strings.TrimSpace(value)
		switch option {
		case "Match_Regex":
			filter.match = regexp.MustCompile(value)
		case "Regex", "Exclude":
			key, pattern, _ := strings.Cut(value, " ")
			filter.rules = append(filter.rules, logRule{option == "Regex", key, regexp.MustCompile(pattern)})
		}
	}
	return filter
}

type podLine struct{ namespace, pod, container, log string }

func (l podLine) shipped(filters []logFilter) bool {
	tag := "kube.var.log.containers." + l.pod + "_" + l.namespace + "_" + l.container + "-0123abcd.log"
	record := map[string]string{"pod_name": l.pod, "container_name": l.container, "log": l.log}
	return !slices.ContainsFunc(filters, func(f logFilter) bool {
		return f.match.MatchString(tag) && f.rejects(record)
	})
}

func (f logFilter) rejects(record map[string]string) bool {
	return slices.ContainsFunc(f.rules, func(rule logRule) bool {
		return rule.pattern.MatchString(record[rule.key]) != rule.keep
	})
}

func TestNewRelicShipsAppLogsAndAlertLines(t *testing.T) {
	filters := newRelicLogFilters(t)
	for _, tc := range []struct {
		name  string
		line  podLine
		ships bool
	}{
		{"service error", podLine{"app", "sesame-1", "sesame", `{"level":"error","message":"lane operation failed"}`}, true},
		{"service event", podLine{"db", "users-1", "users", `{"level":"info","message":"users service ready"}`}, true},
		{"library warning", podLine{"app", "twitch-ingress-1", "ingress", `{"entity.name":"x","level":"warning","message":"runtime diagnostic at Elixir.Cluster.Logger.warn/2"}`}, true},
		{"library chatter", podLine{"app", "twitch-ingress-1", "ingress", `{"entity.name":"x","level":"info","message":"runtime diagnostic at Elixir.Cluster.Logger.info/2"}`}, false},
		{"stage profile", podLine{"app", "sesame-1", "sesame", `{"level":"info","message":"stage profile","stage":"nats.consume"}`}, false},
		{"automod trial", podLine{"app", "automod-trial-shadow-1", "observer", `{"level":"error","message":"nats asynchronous error"}`}, false},
		{"proxy sidecar", podLine{"app", "gossip-1", "warp", "WARN Watchdog reports that daemon has disconnected"}, false},
		{"backup job output", podLine{"db", "backup-1", "dump", "schemas: admin users"}, false},
		{"nats quorum alert", podLine{"messaging", "nats-0", "nats", "[WRN] JetStream cluster consumer 'A > DATA > c' has NO quorum, stalled."}, true},
		{"nats slow alert", podLine{"messaging", "nats-0", "nats", `[WRN] Internal subscription on "x" took too long: 2s`}, true},
		{"nats client noise", podLine{"messaging", "nats-0", "nats", "[ERR] 10.42.0.1:52490 - cid:84738 - authentication error"}, false},
		{"valkey fsync alert", podLine{"cache", "valkey-node-0", "valkey", "* Asynchronous AOF fsync is taking too long (disk is busy?)."}, true},
		{"sentinel alert", podLine{"cache", "valkey-node-0", "sentinel", "# +sdown master primary 10.42.0.1 6379"}, true},
		{"falco alert", podLine{"observability", "falco-1", "falco", `{"output":"x","priority":"Critical","rule":"Drop and execute new binary in container"}`}, true},
		{"falco notice", podLine{"observability", "falco-1", "falco", `{"output":"x","priority":"Notice","rule":"Redirect STDOUT/STDIN to Network Connection in Container"}`}, false},
		{"valkey housekeeping", podLine{"cache", "valkey-node-0", "valkey", "* Background AOF rewrite finished successfully"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.ships, tc.line.shipped(filters))
		})
	}
}

func TestFalcoSidekickStaysOff(t *testing.T) {
	c := loadHelmCharts(t)["falco"]
	var values struct {
		Sidekick struct {
			Enabled bool `yaml:"enabled"`
		} `yaml:"falcosidekick"`
	}
	require.NoError(t, yaml.Unmarshal([]byte(c.Spec.ValuesContent), &values))
	require.False(t, values.Sidekick.Enabled)
}
