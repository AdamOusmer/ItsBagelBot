// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package k8s

import (
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/util/intstr"
)

const hostnameKey = "kubernetes.io/hostname"

// Application nodes a one-per-node workload can land on; if the fleet shrinks below this, a deadlocking roll passes.
const eligibleHosts = 2

type rollStrategy struct {
	Type          string `yaml:"type"`
	RollingUpdate struct {
		MaxSurge any `yaml:"maxSurge"`
	} `yaml:"rollingUpdate"`
}

type rolloutManifest struct {
	Kind     string     `yaml:"kind"`
	Metadata objectMeta `yaml:"metadata"`
	Spec     struct {
		Replicas       *int         `yaml:"replicas"`
		Strategy       rollStrategy `yaml:"strategy"`
		UpdateStrategy rollStrategy `yaml:"updateStrategy"`
		Template       struct {
			Spec struct {
				Affinity struct {
					PodAntiAffinity struct {
						Required []antiTerm `yaml:"requiredDuringSchedulingIgnoredDuringExecution"`
					} `yaml:"podAntiAffinity"`
				} `yaml:"affinity"`
				Spread []spreadConstraint `yaml:"topologySpreadConstraints"`
			} `yaml:"spec"`
		} `yaml:"template"`
	} `yaml:"spec"`
}

type antiTerm struct {
	MatchLabelKeys []string `yaml:"matchLabelKeys"`
	TopologyKey    string   `yaml:"topologyKey"`
}

func (a antiTerm) globalPin() bool {
	return a.TopologyKey == hostnameKey && !slices.Contains(a.MatchLabelKeys, "pod-template-hash")
}

func (a antiTerm) hostPin() bool { return a.TopologyKey == hostnameKey }

func (s spreadConstraint) excludesFailedHosts() bool {
	if s.TopologyKey != hostnameKey || s.WhenUnsatisfiable != "DoNotSchedule" {
		return true
	}
	if !slices.Contains(s.MatchLabelKeys, "pod-template-hash") {
		return false
	}
	return s.NodeTaintsPolicy == "Honor" && s.MinDomains == 0
}

func (m rolloutManifest) deadlocks() bool {
	if m.Kind != "Deployment" && m.Kind != "DaemonSet" {
		return false
	}
	pod := m.Spec.Template.Spec
	terms := pod.Affinity.PodAntiAffinity.Required
	if slices.ContainsFunc(terms, antiTerm.globalPin) {
		return m.nodesForRoll() > eligibleHosts
	}
	if m.Kind == "DaemonSet" {
		return slices.ContainsFunc(terms, antiTerm.hostPin) && m.nodesForRoll() > eligibleHosts
	}
	if m.Spec.Replicas != nil && *m.Spec.Replicas > eligibleHosts {
		return slices.ContainsFunc(terms, antiTerm.hostPin)
	}
	return false
}

func (m rolloutManifest) nodesForRoll() int {
	replicas, st, surge := 1, m.Spec.Strategy, "25%"
	if m.Spec.Replicas != nil {
		replicas = *m.Spec.Replicas
	}
	if m.Kind == "DaemonSet" {
		replicas, st, surge = eligibleHosts, m.Spec.UpdateStrategy, "0"
	}
	if st.Type == "Recreate" || st.Type == "OnDelete" {
		return replicas
	}
	if st.RollingUpdate.MaxSurge != nil {
		surge = fmt.Sprint(st.RollingUpdate.MaxSurge)
	}
	parsed := intstr.Parse(surge)
	extra, err := intstr.GetScaledValueFromIntOrPercent(&parsed, replicas, true)
	if err != nil {
		return replicas + eligibleHosts
	}
	return replicas + extra
}

func TestOnePerNodeRollsFitTheEligibleHosts(t *testing.T) {
	var deadlocks []string
	for _, filename := range manifestFilenames(t) {
		for _, m := range decodeFile[rolloutManifest](t, filename) {
			if m.deadlocks() {
				deadlocks = append(deadlocks, fmt.Sprintf("%s %s/%s needs %d nodes", m.Kind, m.Metadata.Namespace, m.Metadata.Name, m.nodesForRoll()))
			}
		}
	}

	assert.Empty(t, deadlocks, "scope required hostname anti-affinity to each revision or keep the rollout within %d workers", eligibleHosts)
}

func TestHardSpreadExcludesUnavailableWorkers(t *testing.T) {
	for _, filename := range manifestFilenames(t) {
		for _, m := range decodeFile[rolloutManifest](t, filename) {
			for _, rule := range m.Spec.Template.Spec.Spread {
				assert.True(t, rule.excludesFailedHosts(), "%s must spread each revision across eligible hosts, honoring taints without a minimum domain count", m.Metadata.Name)
			}
		}
	}
}
