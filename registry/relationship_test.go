package registry

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/meshery/meshkit/encoding"
	"github.com/meshery/meshkit/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcessRelationshipsWritesV1Beta2SchemaVersion(t *testing.T) {
	Log = SetupLogger("relationship-test", false, io.Discard)

	outputDir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(outputDir, "kubernetes", "v1.0.0", "v1.0.0"), 0o755))

	helper := &RelationshipCSVHelper{
		Relationships: []RelationshipCSV{
			{
				Model:             "kubernetes",
				Version:           "v1.0.0",
				KIND:              "edge",
				Type:              "binding",
				Status:            "approved",
				SubType:           "firewall",
				PublishToRegistry: "true",
				Filename:          "edge-binding-firewall.json",
			},
		},
	}

	ProcessRelationships(helper, make(chan RelationshipCSV, 1), outputDir)

	relationshipPath := filepath.Join(outputDir, "kubernetes", "v1.0.0", "v1.0.0", "relationships", "edge-binding-firewall.json")
	relationshipBytes, err := os.ReadFile(relationshipPath)
	require.NoError(t, err)

	var document map[string]any
	require.NoError(t, encoding.Unmarshal(relationshipBytes, &document))
	assert.Equal(t, schema.RelationshipSchemaVersionV1Beta2, document["schemaVersion"])
}

func TestProcessRelationshipsUsesRenamedModelDirectory(t *testing.T) {
	for _, tt := range []struct {
		name    string
		version string
	}{
		{name: "wildcard version", version: "*"},
		{name: "explicit version", version: "v2.14.0"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			Log = SetupLogger("relationship-rename-test", false, io.Discard)

			outputDir := t.TempDir()
			require.NoError(t, os.MkdirAll(filepath.Join(outputDir, "monitor.azure.com", "v2.14.0", "v1.0.0"), 0o755))

			helper := &RelationshipCSVHelper{
				ModelRenames: map[string]string{"azure-service-operator": "monitor.azure.com"},
				Relationships: []RelationshipCSV{
					{
						Model:             "azure-service-operator",
						Version:           tt.version,
						KIND:              "edge",
						Type:              "binding",
						Status:            "approved",
						SubType:           "firewall",
						PublishToRegistry: "true",
						Filename:          "edge-binding-firewall.json",
					},
				},
			}

			ProcessRelationships(helper, make(chan RelationshipCSV, 1), outputDir)

			relationshipPath := filepath.Join(outputDir, "monitor.azure.com", "v2.14.0", "v1.0.0", "relationships", "edge-binding-firewall.json")
			relationshipBytes, err := os.ReadFile(relationshipPath)
			require.NoError(t, err)

			var document map[string]any
			require.NoError(t, encoding.Unmarshal(relationshipBytes, &document))
			modelRef, ok := document["model"].(map[string]any)
			require.True(t, ok, "relationship document has no model reference: %s", relationshipBytes)
			assert.Equal(t, "monitor.azure.com", modelRef["name"])
		})
	}
}
