package converter

import (
	"gopkg.in/yaml.v3"
)

func BuildControlCatalogYAML(extracted map[string]any, gemaraVersion string) (string, error) {
	catalog := map[string]any{
		"metadata": map[string]any{
			"id":             getString(extracted, "metadata_id", "extracted-control-catalog"),
			"type":           "ControlCatalog",
			"description":    getString(extracted, "metadata_description", ""),
			"gemara-version": gemaraVersion,
			"author": map[string]any{
				"id":   "gemara-playground",
				"name": "gemara-playground",
				"type": "Software",
			},
			"draft": true,
		},
		"title": getString(extracted, "title", "Extracted Control Catalog"),
	}

	if groups := getSlice(extracted, "groups"); len(groups) > 0 {
		var gList []map[string]any
		for _, g := range groups {
			gm := toMap(g)
			gList = append(gList, map[string]any{
				"id":          getString(gm, "id", ""),
				"title":       getString(gm, "title", ""),
				"description": getString(gm, "description", ""),
			})
		}
		catalog["groups"] = gList
	}

	if controls := getSlice(extracted, "controls"); len(controls) > 0 {
		var cList []map[string]any
		for _, c := range controls {
			cm := toMap(c)
			ctrl := map[string]any{
				"id":        getString(cm, "id", ""),
				"title":     getString(cm, "title", ""),
				"group":     getString(cm, "group", ""),
				"objective": getString(cm, "objective", ""),
				"state":     "Draft",
			}

			if ars := getSlice(cm, "assessment_requirements"); len(ars) > 0 {
				var arList []map[string]any
				for _, ar := range ars {
					arm := toMap(ar)
					arEntry := map[string]any{
						"id":            getString(arm, "id", ""),
						"text":          getString(arm, "text", ""),
						"state":         "Draft",
						"applicability": getStringSlice(arm, "applicability", []string{"all"}),
					}
					if rec := getString(arm, "recommendation", ""); rec != "" {
						arEntry["recommendation"] = rec
					}
					arList = append(arList, arEntry)
				}
				ctrl["assessment-requirements"] = arList
			}
			cList = append(cList, ctrl)
		}
		catalog["controls"] = cList
	}

	out, err := yaml.Marshal(catalog)
	if err != nil {
		return "", err
	}
	return string(out), nil
}
