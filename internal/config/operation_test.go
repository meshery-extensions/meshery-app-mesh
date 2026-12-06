package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/layer5io/meshery-adapter-library/adapter"
	"github.com/layer5io/meshery-adapter-library/meshes"
)

// Operations is built once, when the package loads, from App Mesh release
// tags fetched over the network. These tests check what does not depend on
// those tags.

func TestOperationsDeclareAppMeshOperations(t *testing.T) {
	tests := []struct {
		key         string
		category    meshes.OpCategory
		description string
	}{
		{AppMeshOperation, meshes.OpCategory_INSTALL, "AWS App Mesh"},
		{LabelNamespace, meshes.OpCategory_CONFIGURE, "Automatic Sidecar Injection"},
		{PrometheusAddon, meshes.OpCategory_CONFIGURE, "Add-on: Prometheus"},
		{GrafanaAddon, meshes.OpCategory_CONFIGURE, "Add-on: Grafana"},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			op, ok := Operations[tt.key]
			if !ok || op == nil {
				t.Fatalf("Operations has no %q operation", tt.key)
			}
			if op.Type != int32(tt.category) {
				t.Errorf("Type = %v, want %v", meshes.OpCategory(op.Type), tt.category)
			}
			if op.Description != tt.description {
				t.Errorf("Description = %q, want %q", op.Description, tt.description)
			}
		})
	}
}

func TestAppMeshOperationKeyIsTheSMPName(t *testing.T) {
	if AppMeshOperation != "app_mesh" {
		t.Errorf("AppMeshOperation = %q, want %q", AppMeshOperation, "app_mesh")
	}
}

func TestAddonOperationsReferenceChartAndServicePatch(t *testing.T) {
	addons := map[string]string{
		PrometheusAddon: "appmesh-prometheus",
		GrafanaAddon:    "appmesh-grafana",
	}
	for key, service := range addons {
		t.Run(key, func(t *testing.T) {
			op := Operations[key]
			if op == nil {
				t.Fatalf("Operations has no %q operation", key)
			}
			props := op.AdditionalProperties
			if props[ServiceName] != service {
				t.Errorf("%s = %q, want %q", ServiceName, props[ServiceName], service)
			}
			chart := props[HelmChartURL]
			if !strings.HasPrefix(chart, "https://aws.github.io/eks-charts/"+service+"-") || !strings.HasSuffix(chart, ".tgz") {
				t.Errorf("%s = %q, want an eks-charts %s .tgz URL", HelmChartURL, chart, service)
			}
			// The adapter resolves file:// paths from the repository root.
			patch, ok := strings.CutPrefix(props[ServicePatchFile], "file://")
			if !ok {
				t.Fatalf("%s = %q, want a file:// path", ServicePatchFile, props[ServicePatchFile])
			}
			data, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(patch)))
			if err != nil {
				t.Fatalf("reading service patch: %v", err)
			}
			if !json.Valid(data) {
				t.Errorf("service patch %s is not valid JSON", patch)
			}
		})
	}
}

func TestGetOperationsKeepsExistingOperations(t *testing.T) {
	existing := &adapter.Operation{
		Type:        int32(meshes.OpCategory_CUSTOM),
		Description: "Existing operation",
	}
	ops := getOperations(adapter.Operations{"existing": existing})

	if ops["existing"] != existing {
		t.Errorf("getOperations replaced or dropped an operation it was given")
	}
	for _, key := range []string{AppMeshOperation, LabelNamespace, PrometheusAddon, GrafanaAddon} {
		if ops[key] == nil {
			t.Errorf("getOperations did not add %q", key)
		}
	}
	if len(ops) != 5 {
		t.Errorf("getOperations returned %d operations, want 5", len(ops))
	}
	for _, version := range ops[AppMeshOperation].Versions {
		if version == "" {
			t.Errorf("App Mesh versions contain an empty version")
		}
	}
}
