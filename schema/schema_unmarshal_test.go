package schema

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSchema_UnmarshalJSON_TemplateDocument proves that a Schema inside a larger document reads
// its element, skips a property it cannot parse, and ignores the list form of "required".
func TestSchema_UnmarshalJSON_TemplateDocument(t *testing.T) {

	var template struct {
		TemplateID  string `json:"templateId"  bson:"templateId"`  // Internal name/token other objects (like streams) will use to reference this Template.
		Label       string `json:"label"       bson:"label"`       // Human-readable label used in management UI.
		Description string `json:"description" bson:"description"` // Human-readable long-description text used in management UI.
		Category    string `json:"category"    bson:"category"`    // Human-readable category (grouping) used in management UI.
		IconURL     string `json:"iconUrl"     bson:"iconUrl"`     // Icon image used in management UI.
		URL         string `json:"url"         bson:"url"`         // URL where this template is published
		Schema      Schema `json:"schema"      bson:"schema"`      // JSON Schema that describes the data required to populate this Template.
	}

	data := []byte(`{
		"label": "Article Template",
		"schema": {
			"url": "example.com/test-template",
			"title": "Test Template Schema",
			"type": "object",
			"properties": {
				"class": {
					"type": "string"
				},
				"title": {
					"type": "string",
					"description": "The human-readable title for this article"
				},
				"body": {
					"type": "string",
					"description": "The HTML content for this article"
				},
				"persons": {
					"description": "Array of people to render on the page",
					"type": "array",
					"items": {
						"type": "object",
						"properties": {
							"name": {
								"type": "string"
							},
							"email": {
								"type":"string"
							}
						}
					}
				},
				"friends": {
				"type" : "array",
				"items" : { "title" : "REFERENCE", "$ref" : "#" }
				}
			},
			"required": ["class", "title", "body", "persons"]
		},
		"states": {
			"DEFAULT": {
				"label": "Default",
				"views": ["DEFAULT", "DETAIL"]
			}
		},
		"views": {
			"DEFAULT": {
				"label": "Default",
				"file":  "default.html"
			},
			"DETAIL": {
				"label": "Detail",
				"file":  "detail.html"
			}
		}
	}

	`)

	require.NoError(t, json.Unmarshal(data, &template))
	require.Equal(t, "Article Template", template.Label)

	// A list of names under "required" is not part of this dialect, so every property stays
	// optional.  "friends" names its items with "$ref", which this package does not resolve,
	// so that property is skipped rather than failing the document.
	expected := Object{
		Properties: ElementMap{
			"class": String{},
			"title": String{},
			"body":  String{},
			"persons": Array{Items: Object{Properties: ElementMap{
				"name":  String{},
				"email": String{},
			}}},
		},
	}

	require.Equal(t, expected, template.Schema.Element)
	require.NotContains(t, template.Schema.Element.(Object).Properties, "friends")
}
