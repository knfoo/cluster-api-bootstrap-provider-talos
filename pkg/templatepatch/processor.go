// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

// Package templatepatch renders strategicPatches with Go's text/template engine.
package templatepatch

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"
)

// ProcessTemplates renders each strategic patch template with data and returns the resulting
// patches. missingkey=error fails the render when a key is missing from data, so "<no value>"
// never reaches the machine configuration.
func ProcessTemplates(templates []string, data map[string]any) ([]string, error) {
	if len(templates) == 0 {
		return nil, nil
	}

	if data == nil {
		data = map[string]any{}
	}

	results := make([]string, 0, len(templates))

	for i, tmplStr := range templates {
		tmpl, err := template.New(fmt.Sprintf("templatepatch-%d", i)).Option("missingkey=error").Parse(tmplStr)
		if err != nil {
			return nil, fmt.Errorf("failed to parse template patch %d (%s): %w", i, templateSnippet(tmplStr), err)
		}

		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, data); err != nil {
			return nil, fmt.Errorf("failed to execute template patch %d (%s): %w", i, templateSnippet(tmplStr), err)
		}

		rendered := strings.TrimSpace(buf.String())
		if rendered != "" {
			results = append(results, rendered)
		}
	}

	return results, nil
}

// templateSnippet returns the first line of a template, truncated, for error messages.
func templateSnippet(tmpl string) string {
	line, _, _ := strings.Cut(tmpl, "\n")

	runes := []rune(line)
	if len(runes) > 60 {
		return string(runes[:60]) + "..."
	}

	return line
}
