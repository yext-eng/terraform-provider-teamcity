package teamcity

import (
	"testing"

	"github.com/hashicorp/terraform/config"
	"github.com/hashicorp/terraform/helper/schema"
	"github.com/hashicorp/terraform/terraform"
)

func TestBuildStepConditionsState(t *testing.T) {
	resource := resourceBuildConfig()

	for _, kind := range []string{"cmd_line", "powershell"} {
		t.Run(kind, func(t *testing.T) {
			rawStep := map[string]interface{}{
				"type": kind,
				"name": "Release",
				"code": "echo release",
				"condition": []interface{}{
					map[string]interface{}{"parameter": "env.RELEASE_TAG", "operator": "exists"},
					map[string]interface{}{"parameter": "env.OPTIONAL", "operator": "equals", "value": ""},
				},
			}
			raw := map[string]interface{}{
				"name":       "Release",
				"project_id": "ReleaseProject",
				"step":       []interface{}{rawStep},
			}
			data := schema.TestResourceDataRaw(t, resource.Schema, raw)
			steps, err := expandBuildSteps(data.Get("step"))
			if err != nil {
				t.Fatal(err)
			}

			flattened, err := flattenBuildStep(steps[0])
			if err != nil {
				t.Fatal(err)
			}
			conditions := flattened["condition"].([]map[string]interface{})
			if _, ok := conditions[0]["value"]; ok {
				t.Fatal("exists condition unexpectedly has an operand")
			}
			if conditions[1]["value"] != "" {
				t.Fatal("explicit empty operand was lost")
			}

			data.SetId("Release")
			if err := data.Set("step", []map[string]interface{}{flattened}); err != nil {
				t.Fatal(err)
			}

			assertConditionCount := func(want string) {
				t.Helper()
				cfg, err := config.NewRawConfig(raw)
				if err != nil {
					t.Fatal(err)
				}
				diff, err := resource.Diff(data.State(), terraform.NewResourceConfig(cfg), nil)
				if err != nil {
					t.Fatal(err)
				}
				const count = "step.0.condition.#"
				var change *terraform.ResourceAttrDiff
				if diff != nil {
					change = diff.Attributes[count]
				}
				if want == "" && change == nil {
					return
				}
				if change == nil || change.New != want {
					t.Fatalf("condition count diff = %#v, want %q", change, want)
				}
			}

			assertConditionCount("")
			delete(rawStep, "condition")
			assertConditionCount("0")
		})
	}
}
