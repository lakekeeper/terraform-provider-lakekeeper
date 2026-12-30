package warehouse

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/lakekeeper/terraform-provider-lakekeeper/internal/provider/api"
	"github.com/terraform-community-providers/terraform-plugin-framework-utils/modifiers"
)

var validDeleteProfileTypes = []string{"soft", "hard"}

type DeleteProfileModel struct {
	Type              types.String `tfsdk:"type"`
	ExpirationSeconds types.Int32  `tfsdk:"expiration_seconds"`
}

func (d DeleteProfileModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"type":               types.StringType,
		"expiration_seconds": types.Int32Type,
	}
}

// The delete_profile block is described once, here; the resource schema adds
// its default to each description.
var (
	deleteProfileDescription           = "The delete profile for the warehouse. It can be either a soft or hard delete profile."
	deleteProfileTypeDescription       = fmt.Sprintf("Type of the delete profile. Can be `%s` or `%s`", api.DeleteProfileTypeHard, api.DeleteProfileTypeSoft)
	deleteProfileExpirationDescription = fmt.Sprintf("When the types is `%s`. Entity will be deleted after `expiration_seconds`. Default is `3600`", api.DeleteProfileTypeSoft)
	deleteProfileTypeValidators        = []validator.String{
		stringvalidator.OneOf(api.DeleteProfileTypeHard, api.DeleteProfileTypeSoft),
	}
)

// Equal reports whether two delete profiles have the same type and
// expiration. Either may be nil; nil equals only nil.
func (d *DeleteProfileModel) Equal(o *DeleteProfileModel) bool {
	if d == nil || o == nil {
		return d == o
	}
	return d.Type.Equal(o.Type) && d.ExpirationSeconds.Equal(o.ExpirationSeconds)
}

func deleteProfileResourceSchema() rschema.SingleNestedAttribute {
	return rschema.SingleNestedAttribute{
		MarkdownDescription: deleteProfileDescription + " Default: `" + api.DeleteProfileTypeHard + "`",
		Optional:            true,
		Computed:            true,
		PlanModifiers: []planmodifier.Object{
			modifiers.UnknownAttributesOnUnknown(),
		},
		Attributes: map[string]rschema.Attribute{
			"type": rschema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Validators:          deleteProfileTypeValidators,
				Default:             stringdefault.StaticString(api.DeleteProfileTypeHard),
				MarkdownDescription: deleteProfileTypeDescription + ". Default: `" + api.DeleteProfileTypeHard + "`",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"expiration_seconds": rschema.Int32Attribute{
				Optional:            true,
				MarkdownDescription: deleteProfileExpirationDescription,
				PlanModifiers: []planmodifier.Int32{
					int32planmodifier.UseStateForUnknown(),
				},
			},
		},
		Validators: []validator.Object{deleteProfileValidator{}},
	}
}

func deleteProfileDataSourceSchema() dschema.SingleNestedAttribute {
	return dschema.SingleNestedAttribute{
		MarkdownDescription: deleteProfileDescription,
		Computed:            true,
		Attributes: map[string]dschema.Attribute{
			"type": dschema.StringAttribute{
				Computed:            true,
				Validators:          deleteProfileTypeValidators,
				MarkdownDescription: deleteProfileTypeDescription,
			},
			"expiration_seconds": dschema.Int32Attribute{
				Computed:            true,
				MarkdownDescription: deleteProfileExpirationDescription,
			},
		},
		Validators: []validator.Object{deleteProfileValidator{}},
	}
}

type deleteProfileValidator struct{}

func (v deleteProfileValidator) Description(ctx context.Context) string {
	return "Validates delete_profile fields depending on the type"
}

func (v deleteProfileValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v deleteProfileValidator) ValidateObject(ctx context.Context, req validator.ObjectRequest, resp *validator.ObjectResponse) {
	val := req.ConfigValue

	if val.IsNull() || val.IsUnknown() {
		return
	}

	var deleteProfile DeleteProfileModel

	diags := val.As(ctx, &deleteProfile, basetypes.ObjectAsOptions{})
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if deleteProfile.Type.IsUnknown() {
		return
	}

	// Validation runs before the schema default is applied.
	profileType := deleteProfile.Type.ValueString()
	if deleteProfile.Type.IsNull() {
		profileType = api.DeleteProfileTypeHard
	}

	switch profileType {
	case api.DeleteProfileTypeSoft:
		if deleteProfile.ExpirationSeconds.IsNull() {
			resp.Diagnostics.AddAttributeError(
				path.Root("expiration_seconds"),
				"'expiration_seconds' required for type 'soft'",
				"When 'type' is 'soft', you must set the 'expiration_seconds' attribute.",
			)
		}
	case api.DeleteProfileTypeHard:
		if !deleteProfile.ExpirationSeconds.IsNull() && !deleteProfile.ExpirationSeconds.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root("expiration_seconds"),
				"'expiration_seconds' can't be set for type 'hard'",
				"When 'type' is 'hard', 'expiration_seconds' is not used.",
			)
		}
	default:
		resp.Diagnostics.AddAttributeError(
			path.Root("type"),
			"Unsupported delete profile type",
			fmt.Sprintf("The given type '%s' is not supported. Valid %v", profileType, validDeleteProfileTypes),
		)
	}
}
