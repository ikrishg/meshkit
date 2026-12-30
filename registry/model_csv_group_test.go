package registry

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/meshery/meshkit/encoding"
	_model "github.com/meshery/schemas/models/v1beta1/model"
	modelv1beta2 "github.com/meshery/schemas/models/v1beta2/model"
	"github.com/meshery/schemas/models/v1beta3/component"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type groupedFakePackage struct{}

func (groupedFakePackage) GenerateComponents(string) ([]component.ComponentDefinition, error) {
	return []component.ComponentDefinition{
		{
			Component: component.Component{
				Kind:    "StorageAccount",
				Version: "monitor.azure.com/v1api20210401",
				Schema:  `{}`,
			},
			Model: &modelv1beta2.ModelDefinition{
				Name:        "monitor.azure.com",
				DisplayName: "Monitor Azure",
				Metadata: &modelv1beta2.ModelDefinition_Metadata{
					AdditionalProperties: map[string]interface{}{
						"source_uri": "https://example.invalid/azure.yaml",
					},
				},
			},
		},
	}, nil
}

func (groupedFakePackage) GetVersion() string   { return "v2.14.0" }
func (groupedFakePackage) GetSourceURL() string { return "https://example.invalid/azure.yaml" }
func (groupedFakePackage) GetName() string      { return "azure-service-operator" }

func TestGeneratedGroupModelIdentity(t *testing.T) {
	grouped := func(name, displayName string) component.ComponentDefinition {
		return component.ComponentDefinition{
			Model: &modelv1beta2.ModelDefinition{Name: name, DisplayName: displayName},
		}
	}
	tests := []struct {
		name        string
		comps       []component.ComponentDefinition
		group       string
		wantName    string
		wantDisplay string
	}{
		{
			name:        "consistent generated group matches CSV group",
			comps:       []component.ComponentDefinition{grouped("monitor.azure.com", "Monitor Azure"), grouped("monitor.azure.com", "Monitor Azure")},
			group:       "monitor.azure.com",
			wantName:    "monitor.azure.com",
			wantDisplay: "Monitor Azure",
		},
		{name: "mixed generated groups keep CSV identity", comps: []component.ComponentDefinition{grouped("monitor.azure.com", "Monitor Azure"), grouped("networking.k8s.io", "Networking K8s")}, group: "monitor.azure.com"},
		{name: "generated group differs from CSV group", comps: []component.ComponentDefinition{grouped("networking.k8s.io", "Networking K8s")}, group: "monitor.azure.com"},
		{name: "core resources have no CSV group", comps: []component.ComponentDefinition{grouped("kubernetes", "Kubernetes")}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			name, displayName := generatedGroupModelIdentity(tc.comps, tc.group)
			assert.Equal(t, tc.wantName, name)
			assert.Equal(t, tc.wantDisplay, displayName)
		})
	}
}

func TestGenerateComponentsFromPkgPreservesGeneratedModelIdentity(t *testing.T) {
	previousLog, previousLogError := Log, LogError
	Log = SetupLogger("csv-group-test", false, io.Discard)
	LogError = Log
	t.Cleanup(func() { Log, LogError = previousLog, previousLogError })

	dir := t.TempDir()
	modelDef := _model.ModelDefinition{
		Name:        "azure-service-operator",
		DisplayName: "Azure Service Operator",
		Model:       _model.Model{Version: "v2.14.0"},
	}

	total, written, err := GenerateComponentsFromPkg(groupedFakePackage{}, dir, "v1.0.0", modelDef, "monitor.azure.com")
	require.NoError(t, err)
	assert.Equal(t, 1, total)
	assert.Equal(t, 1, written)

	data, err := os.ReadFile(filepath.Join(dir, "StorageAccount.json"))
	require.NoError(t, err)

	var comp component.ComponentDefinition
	require.NoError(t, encoding.Unmarshal(data, &comp))
	require.NotNil(t, comp.Model)
	assert.Equal(t, "monitor.azure.com", comp.Model.Name)
	assert.Equal(t, "Monitor Azure", comp.Model.DisplayName)
	assert.Equal(t, "v2.14.0", comp.Model.Model.Version)
}
