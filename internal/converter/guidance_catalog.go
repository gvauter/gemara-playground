package converter

import (
	"gopkg.in/yaml.v3"
)

func BuildGuidanceCatalogYAML(extracted map[string]any, gemaraVersion string) (string, error) {
	guidanceType := getString(extracted, "type", "Standard")
	switch guidanceType {
	case "Standard", "Regulation", "Best Practice", "Framework":
	default:
		guidanceType = "Standard"
	}

	catalog := map[string]any{
		"metadata": map[string]any{
			"id":             getString(extracted, "metadata_id", "extracted-guidance-catalog"),
			"type":           "GuidanceCatalog",
			"description":    getString(extracted, "metadata_description", ""),
			"gemara-version": gemaraVersion,
			"author": map[string]any{
				"id":   "gemara-playground",
				"name": "gemara-playground",
				"type": "Software",
			},
			"draft": true,
		},
		"title": getString(extracted, "title", "Extracted Guidance Catalog"),
		"type":  guidanceType,
	}

	if fm := getString(extracted, "front_matter", ""); fm != "" {
		catalog["front-matter"] = fm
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

	if guidelines := getSlice(extracted, "guidelines"); len(guidelines) > 0 {
		var glList []map[string]any
		for _, gl := range guidelines {
			glm := toMap(gl)
			entry := map[string]any{
				"id":        getString(glm, "id", ""),
				"title":     getString(glm, "title", ""),
				"group":     getString(glm, "group", ""),
				"objective": getString(glm, "objective", ""),
				"state":     "Draft",
			}

			if app := getStringSlice(glm, "applicability", nil); len(app) > 0 {
				entry["applicability"] = app
			}
			if rec := getStringSlice(glm, "recommendations", nil); len(rec) > 0 {
				entry["recommendations"] = rec
			}
			if rat, ok := glm["rationale"]; ok {
				rm := toMap(rat)
				entry["rationale"] = map[string]any{
					"importance": getString(rm, "importance", ""),
					"goals":     getStringSlice(rm, "goals", nil),
				}
			}
			if stmts := getSlice(glm, "statements"); len(stmts) > 0 {
				var sList []map[string]any
				for _, s := range stmts {
					sm := toMap(s)
					se := map[string]any{
						"id":   getString(sm, "id", ""),
						"text": getString(sm, "text", ""),
					}
					if t := getString(sm, "title", ""); t != "" {
						se["title"] = t
					}
					sList = append(sList, se)
				}
				entry["statements"] = sList
			}
			glList = append(glList, entry)
		}
		catalog["guidelines"] = glList
	}

	out, err := yaml.Marshal(catalog)
	if err != nil {
		return "", err
	}
	return string(out), nil
}
