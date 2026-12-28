package baiducloud

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/helper/schema"
)

func TestBuildBosBucketLifecyclePayload(t *testing.T) {
	rules := []interface{}{
		map[string]interface{}{
			"id":       "expire-14d",
			"status":   "enabled",
			"resource": schema.NewSet(schema.HashString, []interface{}{"example-bucket/*"}),
			"condition": []interface{}{
				map[string]interface{}{
					"time": []interface{}{
						map[string]interface{}{
							"date_greater_than": "$(lastModified)+P14D",
						},
					},
				},
			},
			"action": []interface{}{
				map[string]interface{}{
					"name":          "DeleteObject",
					"storage_class": "",
				},
			},
		},
	}

	raw, err := buildBosBucketLifecyclePayload(rules)
	if err != nil {
		t.Fatalf("buildBosBucketLifecyclePayload failed: %v", err)
	}
	got := string(raw)

	if strings.Contains(got, `"objectSize"`) || strings.Contains(got, `"not"`) {
		t.Fatalf("expected payload without empty objectSize/not fields, got: %s", got)
	}
	expected := `{"rule":[{"id":"expire-14d","status":"enabled","resource":["example-bucket/*"],"condition":{"time":{"dateGreaterThan":"$(lastModified)+P14D"}},"action":{"name":"DeleteObject"}}]}`
	if got != expected {
		t.Errorf("unexpected JSON payload:\n got: %s\nwant: %s", got, expected)
	}
}
