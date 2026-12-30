package warehouse_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/lakekeeper/terraform-provider-lakekeeper/internal/provider/warehouse"
)

func TestDeleteProfileModel_Equal(t *testing.T) {
	soft60 := &warehouse.DeleteProfileModel{Type: types.StringValue("soft"), ExpirationSeconds: types.Int32Value(60)}
	hard := &warehouse.DeleteProfileModel{Type: types.StringValue("hard"), ExpirationSeconds: types.Int32Null()}

	tests := []struct {
		name string
		a, b *warehouse.DeleteProfileModel
		want bool
	}{
		{"same soft", soft60, &warehouse.DeleteProfileModel{Type: types.StringValue("soft"), ExpirationSeconds: types.Int32Value(60)}, true},
		{"same hard", hard, &warehouse.DeleteProfileModel{Type: types.StringValue("hard"), ExpirationSeconds: types.Int32Null()}, true},
		{"other type", soft60, hard, false},
		{"other expiration", soft60, &warehouse.DeleteProfileModel{Type: types.StringValue("soft"), ExpirationSeconds: types.Int32Value(120)}, false},
		{"nil and set", nil, hard, false},
		{"set and nil", hard, nil, false},
		{"both nil", nil, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.Equal(tt.b); got != tt.want {
				t.Errorf("Equal = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDeleteProfileValidation(t *testing.T) {
	profile := warehouse.ResourceSchema().Attributes["delete_profile"].(schema.SingleNestedAttribute)
	expiration := types.Int32Value(60)
	hard := types.StringValue("hard")
	soft := types.StringValue("soft")
	for _, tt := range []struct {
		name      string
		kind      types.String
		seconds   types.Int32
		wantError string
	}{
		{"unknown type", types.StringUnknown(), expiration, ""},
		{"unsupported type", types.StringValue("other"), expiration, "Unsupported delete profile type"},
		{"empty type", types.StringValue(""), types.Int32Null(), "Unsupported delete profile type"},
		{"default", types.StringNull(), types.Int32Null(), ""},
		{"default with expiration", types.StringNull(), expiration, "'expiration_seconds' can't be set for type 'hard'"},
		{"hard", hard, types.Int32Null(), ""},
		{"hard with expiration", hard, expiration, "'expiration_seconds' can't be set for type 'hard'"},
		{"hard with unknown expiration", hard, types.Int32Unknown(), ""},
		{"soft", soft, expiration, ""},
		{"soft without expiration", soft, types.Int32Null(), "'expiration_seconds' required for type 'soft'"},
		{"soft with unknown expiration", soft, types.Int32Unknown(), ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			value := types.ObjectValueMust(warehouse.DeleteProfileModel{}.AttributeTypes(), map[string]attr.Value{
				"type": tt.kind, "expiration_seconds": tt.seconds,
			})
			var resp validator.ObjectResponse
			for _, v := range profile.Validators {
				v.ValidateObject(t.Context(), validator.ObjectRequest{ConfigValue: value}, &resp)
			}
			var got string
			if resp.Diagnostics.HasError() {
				got = resp.Diagnostics.Errors()[0].Summary()
			}
			if got != tt.wantError {
				t.Errorf("validation error = %q, want %q", got, tt.wantError)
			}
		})
	}
}
