// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package staging

import (
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
	"k8s.io/apimachinery/pkg/api/resource"
)

type container struct {
	Name      string
	Image     string
	Resources map[string]map[string]string
	Mounts    []struct {
		Name string
		Path string `yaml:"mountPath"`
	} `yaml:"volumeMounts"`
}

type pod struct {
	Spec struct {
		Priority         string                  `yaml:"priorityClassName"`
		Restart          string                  `yaml:"restartPolicy"`
		Deadline         int                     `yaml:"activeDeadlineSeconds"`
		ImagePullSecrets []struct{ Name string } `yaml:"imagePullSecrets"`
		Credentials      *bool                   `yaml:"automountServiceAccountToken"`
		Init             []container             `yaml:"initContainers"`
		Containers       []container
	}
}

func load(t *testing.T, path string, target any) {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NoError(t, yaml.Unmarshal(data, target))
}

func TestStagingRemainsIdle(t *testing.T) {
	var k struct{ Resources []string }
	load(t, "kustomization.yaml", &k)
	require.ElementsMatch(t, []string{"admission.yaml", "isolation.yaml"}, k.Resources)
	for _, path := range k.Resources {
		checkIdle(t, path)
	}
}

func checkIdle(t *testing.T, path string) {
	f, err := os.Open(path)
	require.NoError(t, err)
	defer f.Close()
	dec := yaml.NewDecoder(f)
	for {
		var doc struct{ Kind string }
		err := dec.Decode(&doc)
		if err == io.EOF {
			return
		}
		require.NoError(t, err)
		require.Contains(t, []string{"Namespace", "ServiceAccount", "PriorityClass", "ResourceQuota", "NetworkPolicy", "CiliumNetworkPolicy", "ValidatingAdmissionPolicy", "ValidatingAdmissionPolicyBinding"}, doc.Kind)
	}
}

func TestDisposablePod(t *testing.T) {
	var p pod
	load(t, "run/pod.yaml", &p)
	s := p.Spec
	require.Equal(t, []any{"bagel-staging", "Never", 900}, []any{s.Priority, s.Restart, s.Deadline})
	require.NotNil(t, s.Credentials)
	require.False(t, *s.Credentials)
	require.Len(t, s.Init, 2)
	names := []string{}
	for _, c := range s.Containers {
		names = append(names, c.Name)
		require.Equal(t, s.Init[1].Image, c.Image)
		checkStorage(t, c)
	}
	require.ElementsMatch(t, []string{"commands", "modules", "loyalty", "users", "projector", "sesame"}, names)
	checkQuota(t, append(s.Init, s.Containers...))
}

func TestStagingPullSecret(t *testing.T) {
	var p pod
	load(t, "run/pod.yaml", &p)
	refs := p.Spec.ImagePullSecrets
	require.Len(t, refs, 1)
	require.Equal(t, "ghcr-pull", refs[0].Name)
}

func checkStorage(t *testing.T, c container) {
	switch c.Name {
	case "commands", "modules", "loyalty", "users":
		require.Len(t, c.Mounts, 1)
		require.Equal(t, []string{c.Name, "/state"}, []string{c.Mounts[0].Name, c.Mounts[0].Path})
	default:
		require.Empty(t, c.Mounts)
	}
}

func stagingQuota(t *testing.T) map[string]string {
	t.Helper()
	f, err := os.Open("isolation.yaml")
	require.NoError(t, err)
	defer f.Close()
	dec := yaml.NewDecoder(f)
	for {
		var doc struct {
			Kind string
			Spec struct{ Hard map[string]string }
		}
		require.NoError(t, dec.Decode(&doc), "missing staging quota")
		if doc.Kind == "ResourceQuota" {
			return doc.Spec.Hard
		}
	}
}

func checkQuota(t *testing.T, cs []container) {
	totals := map[string]resource.Quantity{}
	for _, c := range cs {
		for _, kind := range []string{"requests", "limits"} {
			addResources(t, totals, kind, c.Resources[kind])
		}
	}
	hard := stagingQuota(t)
	for key, total := range totals {
		limit, err := resource.ParseQuantity(hard[key])
		require.NoError(t, err, key)
		require.LessOrEqual(t, total.Cmp(limit), 0, key)
	}
}

func addResources(t *testing.T, totals map[string]resource.Quantity, kind string, values map[string]string) {
	for _, name := range []string{"cpu", "memory", "ephemeral-storage"} {
		key := kind + "." + name
		q, err := resource.ParseQuantity(values[name])
		require.NoError(t, err)
		total := totals[key]
		total.Add(q)
		totals[key] = total
	}
}
