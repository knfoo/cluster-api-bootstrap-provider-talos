// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

package machineconfig

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	jsonpatch "github.com/evanphx/json-patch"
	"github.com/siderolabs/talos/pkg/machinery/config/configpatcher"
	"github.com/siderolabs/talos/pkg/machinery/config/encoder"

	bootstrapv1beta1 "github.com/siderolabs/cluster-api-bootstrap-provider-talos/api/v1beta1"
	"github.com/siderolabs/cluster-api-bootstrap-provider-talos/pkg/templatepatch"
)

// PatchInput is the patching half of a machine configuration.
type PatchInput struct {
	// ConfigPatches are RFC6902 JSON patches applied to the machine config.
	ConfigPatches []bootstrapv1beta1.ConfigPatches

	// StrategicPatches are the user's strategic merge patches.
	StrategicPatches []string

	// StdPatches are the standard strategic patches returned by Generate.
	StdPatches []string

	// TemplateData is the data the strategic patch templates are rendered with.
	TemplateData map[string]any

	// MetadataPending skips patches containing template expressions until the metadata is
	// available, so the bootstrap data can be written without them.
	MetadataPending bool
}

// ApplyPatches returns the machine configuration in base with the patches of
// in applied to it.
func ApplyPatches(base string, in PatchInput) (string, error) {
	data := base

	// Handle JSON6902 patches to the machine config if they were specified.
	// Note this applies to both pre-generated and user-provided configs.
	if len(in.ConfigPatches) > 0 {
		marshalledPatches, err := json.Marshal(in.ConfigPatches)
		if err != nil {
			return "", fmt.Errorf("failure marshalling config patches: %w", err)
		}

		patch, err := jsonpatch.DecodePatch(marshalledPatches)
		if err != nil {
			return "", fmt.Errorf("failure decoding config patches from talosconfig to rfc6902 patch: %w", err)
		}

		patchedBytes, err := configpatcher.JSON6902([]byte(data), patch)
		if err != nil {
			return "", err
		}

		data = string(patchedBytes)
	}

	// The user's patches plus the standard patches from the generator.
	strategicPatches := slices.Concat(in.StrategicPatches, in.StdPatches)

	if in.TemplateData != nil && len(strategicPatches) > 0 {
		rendered, err := templatepatch.ProcessTemplates(strategicPatches, in.TemplateData)
		if err != nil {
			return "", fmt.Errorf("rendering strategicPatches templates: %w", err)
		}

		strategicPatches = rendered
	}

	if len(strategicPatches) > 0 {
		patches := make([]configpatcher.Patch, 0, len(strategicPatches))

		for _, strategicPatch := range strategicPatches {
			// A patch with an unrendered template expression is not valid YAML.
			if in.MetadataPending && strings.Contains(strategicPatch, "{{") {
				continue
			}

			patch, err := configpatcher.LoadPatch([]byte(strategicPatch))
			if err != nil {
				return "", fmt.Errorf("failure loading StrategicPatch: %w", err)
			}

			patches = append(patches, patch)
		}

		out, err := configpatcher.Apply(configpatcher.WithBytes([]byte(data)), patches)
		if err != nil {
			return "", fmt.Errorf("failure applying StrategicPatches: %w", err)
		}

		outCfg, err := out.Config()
		if err != nil {
			return "", fmt.Errorf("failure converting result to bytes: %w", err)
		}

		data, err = outCfg.EncodeString(encoder.WithComments(encoder.CommentsDisabled))
		if err != nil {
			return "", fmt.Errorf("failure converting config to string: %w", err)
		}
	}

	return data, nil
}
