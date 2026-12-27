package config

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/aethiopicuschan/goimportsruler/pkg/errs"
	"github.com/stretchr/testify/assert"
	"gopkg.in/yaml.v3"
)

func TestDisallowEntry_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    []disallowEntry
		wantErr bool
	}{
		{
			name:  "string",
			input: `["errors"]`,
			want:  []disallowEntry{{Path: "errors"}},
		},
		{
			name:  "object with replace",
			input: `[{"path": "errors", "replace": "localerr"}]`,
			want:  []disallowEntry{{Path: "errors", Replace: "localerr"}},
		},
		{
			name:  "object without replace",
			input: `[{"path": "errors"}]`,
			want:  []disallowEntry{{Path: "errors"}},
		},
		{
			name:  "mixed",
			input: `[{"path": "errors", "replace": "localerr"}, "github.com/pkg/errors/**"]`,
			want: []disallowEntry{
				{Path: "errors", Replace: "localerr"},
				{Path: "github.com/pkg/errors/**"},
			},
		},
		{
			name:    "object missing path",
			input:   `[{"replace": "localerr"}]`,
			wantErr: true,
		},
		{
			name:    "object with empty path",
			input:   `[{"path": "", "replace": "localerr"}]`,
			wantErr: true,
		},
		{
			name:    "number",
			input:   `[1]`,
			wantErr: true,
		},
		{
			name:    "array",
			input:   `[["errors"]]`,
			wantErr: true,
		},
		{
			name:    "null",
			input:   `[null]`,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var got []disallowEntry
			err := json.Unmarshal([]byte(tc.input), &got)
			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestDisallowEntry_UnmarshalYAML(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    []disallowEntry
		wantErr bool
	}{
		{
			name:  "string",
			input: "- errors\n",
			want:  []disallowEntry{{Path: "errors"}},
		},
		{
			name:  "quoted string",
			input: "- \"github.com/pkg/errors/**\"\n",
			want:  []disallowEntry{{Path: "github.com/pkg/errors/**"}},
		},
		{
			name:  "mapping with replace",
			input: "- path: errors\n  replace: localerr\n",
			want:  []disallowEntry{{Path: "errors", Replace: "localerr"}},
		},
		{
			name:  "mixed",
			input: "- path: errors\n  replace: localerr\n- github.com/pkg/errors/**\n",
			want: []disallowEntry{
				{Path: "errors", Replace: "localerr"},
				{Path: "github.com/pkg/errors/**"},
			},
		},
		{
			name:    "mapping missing path",
			input:   "- replace: localerr\n",
			wantErr: true,
		},
		{
			name:    "number",
			input:   "- 1\n",
			wantErr: true,
		},
		{
			name:    "sequence",
			input:   "- [errors]\n",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var got []disallowEntry
			err := yaml.Unmarshal([]byte(tc.input), &got)
			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestDisallowEntry_Marshal(t *testing.T) {
	t.Parallel()

	entries := []disallowEntry{
		{Path: "github.com/pkg/errors/**"},
		{Path: "errors", Replace: "localerr"},
	}

	t.Run("json", func(t *testing.T) {
		t.Parallel()

		b, err := json.Marshal(entries)
		assert.NoError(t, err)
		assert.JSONEq(t, `["github.com/pkg/errors/**", {"path": "errors", "replace": "localerr"}]`, string(b))

		var got []disallowEntry
		assert.NoError(t, json.Unmarshal(b, &got))
		assert.Equal(t, entries, got)
	})

	t.Run("yaml", func(t *testing.T) {
		t.Parallel()

		b, err := yaml.Marshal(entries)
		assert.NoError(t, err)
		assert.Equal(t, "- github.com/pkg/errors/**\n- path: errors\n  replace: localerr\n", string(b))

		var got []disallowEntry
		assert.NoError(t, yaml.Unmarshal(b, &got))
		assert.Equal(t, entries, got)
	})
}

func TestLoadConfig_Disallow(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		fileName string
		content  string
		want     []DisallowEntry
		wantErr  error
	}{
		{
			name:     "json mixed",
			fileName: "goimportsruler.json",
			content: `{
				"rules": [
					{
						"name": "r",
						"sources": ["**"],
						"disallow": [{"path": "errors", "replace": "localerr"}, "github.com/pkg/errors/**"]
					}
				]
			}`,
			want: []DisallowEntry{
				{path: "errors", replace: "localerr"},
				{path: "github.com/pkg/errors/**"},
			},
		},
		{
			name:     "yaml mixed",
			fileName: "goimportsruler.yaml",
			content: `rules:
  - name: r
    sources: ["**"]
    disallow:
      - path: errors
        replace: localerr
      - github.com/pkg/errors/**
`,
			want: []DisallowEntry{
				{path: "errors", replace: "localerr"},
				{path: "github.com/pkg/errors/**"},
			},
		},
		{
			name:     "json missing path",
			fileName: "goimportsruler.json",
			content:  `{"rules": [{"name": "r", "sources": ["**"], "disallow": [{"replace": "localerr"}]}]}`,
			wantErr:  errs.ErrInvalidFile,
		},
		{
			name:     "yaml invalid type",
			fileName: "goimportsruler.yaml",
			content:  "rules:\n  - name: r\n    sources: [\"**\"]\n    disallow:\n      - 1\n",
			wantErr:  errs.ErrInvalidFile,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			err := os.WriteFile(filepath.Join(dir, tc.fileName), []byte(tc.content), 0o644)
			assert.NoError(t, err)

			cfg, _, err := LoadConfig(dir)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
				return
			}
			assert.NoError(t, err)
			if !assert.NotNil(t, cfg) || !assert.Len(t, cfg.Rules(), 1) {
				return
			}
			assert.Equal(t, tc.want, cfg.Rules()[0].Disallow())
		})
	}
}

func TestExampleConfig_DisallowIsPlainString(t *testing.T) {
	t.Parallel()

	var jsonBuf bytes.Buffer
	assert.NoError(t, ExampleConfig().ToJSON(&jsonBuf))
	assert.Contains(t, jsonBuf.String(), `"disallow": [
        "cmd/**"
      ]`)

	var yamlBuf bytes.Buffer
	assert.NoError(t, ExampleConfig().ToYAML(&yamlBuf))
	assert.Contains(t, yamlBuf.String(), "disallow:\n      - cmd/**\n")
}
