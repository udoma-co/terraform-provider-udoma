package provider

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	v1 "gitlab.com/zestlabs-io/udoma/terraform-provider-udoma/api/v1"
)

func TestCustomFormInputSourceGroupRoundTrip(t *testing.T) {
	for _, inputType := range []v1.FormInputType{
		v1.FORMINPUTTYPE_SINGLE_ROW_SELECT,
		v1.FORMINPUTTYPE_MULTI_ROW_SELECT,
	} {
		t.Run(string(inputType), func(t *testing.T) {
			model := NewCustomFormInputNull()
			model.ID = types.StringValue("tenants_moving_out")
			model.Type = types.StringValue(string(inputType))
			model.SourceGroup = types.StringValue("current_tenants")

			body, err := json.Marshal(model.toApiRequest())
			if err != nil {
				t.Fatalf("could not serialize input: %v", err)
			}

			var resp v1.FormInput
			if err := json.Unmarshal(body, &resp); err != nil {
				t.Fatalf("could not parse input: %v", err)
			}

			got := NewCustomFormInputNull()
			if diags := got.fromApiResponse(&resp); diags.HasError() {
				t.Fatalf("fromApiResponse returned diagnostics: %v", diags.Errors())
			}
			if !got.Type.Equal(model.Type) || !got.SourceGroup.Equal(model.SourceGroup) {
				t.Fatalf("expected %v / %v, got %v / %v", model.Type, model.SourceGroup, got.Type, got.SourceGroup)
			}
		})
	}
}

func TestCustomFormInputWithoutSourceGroupStaysNull(t *testing.T) {
	input := NewCustomFormInputNull()
	resp := &v1.FormInput{Id: "test", Type: v1.FORMINPUTTYPE_TEXT}
	if diags := input.fromApiResponse(resp); diags.HasError() {
		t.Fatalf("fromApiResponse returned diagnostics: %v", diags.Errors())
	}
	if !input.SourceGroup.IsNull() {
		t.Fatalf("expected source_group to be null, got %v", input.SourceGroup)
	}
}

func TestCustomFormActionsRoundTrip(t *testing.T) {
	model := CustomFormModel{
		Layout: []CustomFormItemModel{{
			RefID:   types.StringValue("copy_reporter"),
			RefType: types.StringValue(string(v1.FORMITEMTYPE_ACTION)),
		}},
		Action: []CustomFormActionModel{{
			ID:         types.StringValue("copy_reporter"),
			Label:      types.MapValueMust(types.StringType, map[string]attr.Value{"en": types.StringValue("Copy")}),
			Expression: types.StringValue("({ name: data.reporter.first_name })"),
		}, {
			ID:         types.StringValue("fill_address"),
			Label:      types.MapNull(types.StringType),
			Expression: types.StringValue("({ address: data.property?.address ?? null })"),
			Trigger:    types.StringValue("property"),
		}},
	}

	body, err := json.Marshal(model.toApiRequest())
	if err != nil {
		t.Fatalf("could not serialize form: %v", err)
	}

	var resp v1.CustomForm
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("could not parse form: %v", err)
	}

	var got CustomFormModel
	if diags := got.fromApiResponse(&resp); diags.HasError() {
		t.Fatalf("fromApiResponse returned diagnostics: %v", diags.Errors())
	}
	if !reflect.DeepEqual(got, model) {
		t.Fatalf("expected %v, got %v", model, got)
	}
}

func TestCustomFormWithoutActionsOmitsThem(t *testing.T) {
	for _, form := range []CustomFormModel{{}, {Action: []CustomFormActionModel{}}} {
		body, err := json.Marshal(form.toApiRequest())
		if err != nil {
			t.Fatalf("could not serialize form: %v", err)
		}
		if strings.Contains(string(body), "actions") {
			t.Fatalf("expected no actions, got %s", body)
		}
	}
}

func TestCustomFormActionOmittedFields(t *testing.T) {
	emptyLabel := types.MapValueMust(types.StringType, map[string]attr.Value{})
	label := types.MapValueMust(types.StringType, map[string]attr.Value{"en": types.StringValue("Copy")})

	for name, tc := range map[string]struct {
		label, wantLabel     types.Map
		trigger, wantTrigger types.String
	}{
		"removed values become null": {label, types.MapNull(types.StringType), types.StringValue("property"), types.StringNull()},
		"empty values stay empty":    {emptyLabel, emptyLabel, types.StringValue(""), types.StringValue("")},
	} {
		t.Run(name, func(t *testing.T) {
			action := CustomFormActionModel{Label: tc.label, Trigger: tc.trigger}
			if diags := action.fromApiResponse(&v1.FormAction{Id: "fill", Expression: "({})"}); diags.HasError() {
				t.Fatalf("fromApiResponse returned diagnostics: %v", diags.Errors())
			}
			if !action.Label.Equal(tc.wantLabel) || !action.Trigger.Equal(tc.wantTrigger) {
				t.Fatalf("expected label %v and trigger %v, got %v and %v", tc.wantLabel, tc.wantTrigger, action.Label, action.Trigger)
			}
		})
	}
}
