package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	api "gitlab.com/zestlabs-io/udoma/terraform-provider-udoma/api/v1"
	"gitlab.com/zestlabs-io/udoma/terraform-provider-udoma/internal/client"
	"gitlab.com/zestlabs-io/udoma/terraform-provider-udoma/internal/tf"
)

// Ensure provider defined types fully satisfy framework interfaces.
var (
	_ resource.Resource                = &CaseTemplate{}
	_ resource.ResourceWithConfigure   = &CaseTemplate{}
	_ resource.ResourceWithImportState = &CaseTemplate{}
)

func NewCaseTemplate() resource.Resource {
	return &CaseTemplate{}
}

// CaseTemplate defines the resource implementation.
type CaseTemplate struct {
	client *client.UdomaClient
}

// CaseTemplateModel describes the resource data model.
type CaseTemplateModel struct {
	ID                          types.String       `tfsdk:"id"`
	LastUpdated                 types.String       `tfsdk:"last_updated"`
	CreatedAt                   types.Int64        `tfsdk:"created_at"`
	UpdatedAt                   types.Int64        `tfsdk:"updated_at"`
	Name                        types.String       `tfsdk:"name"`
	Access                      []types.String     `tfsdk:"access"`
	NameExpression              types.String       `tfsdk:"name_expression"`
	Label                       types.Map          `tfsdk:"label"`
	Description                 types.Map          `tfsdk:"description"`
	InfoText                    types.Map          `tfsdk:"info_text"`
	Icon                        types.String       `tfsdk:"icon"`
	CustomInputs                tf.JsonObjectValue `tfsdk:"custom_inputs"`
	Config                      *CaseConfigModel   `tfsdk:"config"`
	AdCategories                []types.String     `tfsdk:"ad_categories"`
	ConfirmationText            types.Map          `tfsdk:"confirmation_text"`
	AiHint                      types.String       `tfsdk:"ai_hint"`
	IncludeAiPriorityAssessment types.Bool         `tfsdk:"include_ai_priority_assessment"`
	IncludeAiSummary            types.Bool         `tfsdk:"include_ai_summary"`
	IsCatalogItem               types.Bool         `tfsdk:"is_catalog_item"`
	RequireEmailConfirmation    types.Bool         `tfsdk:"require_email_confirmation"`
	Version                     types.Int32        `tfsdk:"version"`
}

func (r *CaseTemplate) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_case_template"
}

func (r *CaseTemplate) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{

		MarkdownDescription: "Resource represents a template for raising cases",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "The unique identifier for the case template",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"last_updated": schema.StringAttribute{
				Computed: true,
			},
			"created_at": schema.Int64Attribute{
				Computed:    true,
				Description: "The date and time the template was created",
			},
			"updated_at": schema.Int64Attribute{
				Computed:    true,
				Description: "The date and time the template was last modified",
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The name of the case template, shown in the admin page",
				Validators: []validator.String{
					stringvalidator.LengthAtMost(255),
				},
			},
			"access": schema.ListAttribute{
				Required:    true,
				Description: "The list of accessibility options for the case template",
				ElementType: types.StringType,
				Validators: []validator.List{
					listvalidator.UniqueValues(),
					listvalidator.ValueStringsAre(stringvalidator.OneOf(
						string(api.CASETEMPLATEACCESSIBILITY_PROPERTY_MANAGER),
						string(api.CASETEMPLATEACCESSIBILITY_TENANT),
						string(api.CASETEMPLATEACCESSIBILITY_PUBLIC),
						string(api.CASETEMPLATEACCESSIBILITY_OWNER),
						string(api.CASETEMPLATEACCESSIBILITY_AI_AGENT),
					)),
				},
			},
			"name_expression": schema.StringAttribute{
				Optional:    true,
				Description: "The name expression used to generate the name of cases based on this template",
			},
			"label": schema.MapAttribute{
				Optional:    true,
				Description: "The short label to be displayed on the reporting page",
				ElementType: types.StringType,
			},
			"description": schema.MapAttribute{
				Optional:    true,
				Description: "The description of the case template, shown in the reporting page",
				ElementType: types.StringType,
			},
			"info_text": schema.MapAttribute{
				Optional:    true,
				Description: "A longer introduction text, shown in the case specific reporting page",
				ElementType: types.StringType,
			},
			"icon": schema.StringAttribute{
				Optional:    true,
				Description: "The icon to be displayed on the reporting page",
				Validators: []validator.String{
					stringvalidator.LengthAtMost(50),
				},
			},
			"custom_inputs": schema.StringAttribute{
				Required:    true,
				CustomType:  tf.JsonObjectType{},
				Description: "The custom inputs to be displayed on the reporting page (as serialized JSON)",
			},
			"config": schema.SingleNestedAttribute{
				Optional: true,
				Description: "Defines custom behaviour of a case, based on the case template that was " +
					"used to create it",
				Attributes: CaseConfigModelNestedSchema(),
			},
			"ad_categories": schema.ListAttribute{
				Optional:    true,
				Description: "The list of ad categories for the case template",
				ElementType: types.StringType,
				Validators: []validator.List{
					listvalidator.UniqueValues(),
					listvalidator.ValueStringsAre(stringvalidator.OneOf(
						string(api.CASETEMPLATEADCATEGORYENUM_ELECTRICITY_PROVIDERS),
						string(api.CASETEMPLATEADCATEGORYENUM_GAS_PROVIDERS),
						string(api.CASETEMPLATEADCATEGORYENUM_HOME_INSURANCE),
						string(api.CASETEMPLATEADCATEGORYENUM_INTERNET_PROVIDERS),
					)),
				},
			},
			"confirmation_text": schema.MapAttribute{
				Optional:    true,
				Description: "Text for the confirmation window before submiting case",
				ElementType: types.StringType,
			},
			"ai_hint": schema.StringAttribute{
				Optional:    true,
				Description: "Hint for AI agents working with this template; not shown to tenants.",
			},
			"include_ai_priority_assessment": schema.BoolAttribute{
				Optional:    true,
				Description: "If true, AI will be used to automatically assess the priority of the newly submitted case. High priority cases will have the notification email sent with high importance/priority.",
			},
			"include_ai_summary": schema.BoolAttribute{
				Optional:    true,
				Description: "If true, an AI-generated summary of the submitted case data will be included in the new case notification email sent to the property manager.",
			},
			"require_email_confirmation": schema.BoolAttribute{
				Optional:    true,
				Description: "If true, the reporter of a case raised from a public form or by phone has to confirm it through a link sent to their email address, before the property manager is notified and any automatic actions are executed.",
			},
			"is_catalog_item": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether this entity is represented as a catalog item.",
			},
			"version": schema.Int32Attribute{
				Optional:    true,
				Description: "The version of the case template",
			},
		},
	}
}

func (r *CaseTemplate) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	cl, ok := req.ProviderData.(*client.UdomaClient)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.UdomaClient, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = cl
}

func (r *CaseTemplate) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {

	// Retrieve values from plan
	var plan CaseTemplateModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	createReq, err := plan.toAPIRequest()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Creating Case Template",
			"Could not create API request, unexpected error: "+err.Error(),
		)
		return
	}

	newTemplate, _, err := r.client.GetApi().CreateCaseTemplate(ctx).CreateOrUpdateCaseTemplateRequest(createReq).Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Creating Case Template",
			"Could not create entity in Udoma, unexpected error: "+getApiErrorMessage(err),
		)
		return
	}

	// update the tf struct with the new values
	if err := plan.fromAPI(newTemplate); err != nil {
		resp.Diagnostics.AddError(
			"Error Creating Case Template",
			"Could not process API response, unexpected error: "+err.Error(),
		)
		return
	}

	plan.LastUpdated = types.StringValue(time.Now().Format(time.RFC850))

	// Set state to fully populated data
	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *CaseTemplate) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {

	// Retrieve values from state
	var state CaseTemplateModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	template, httpResp, err := r.client.GetApi().GetCaseTemplate(ctx, state.ID.ValueString()).Execute()
	if httpResp != nil && httpResp.StatusCode == 404 {
		resp.State.RemoveResource(ctx)
		return
	}

	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Case Template",
			"Could not read entity from Udoma, unexpected error: "+getApiErrorMessage(err),
		)
		return
	}

	// update the tf struct with the new values
	if err := state.fromAPI(template); err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Case Template",
			"Could not process API response, unexpected error: "+err.Error(),
		)
		return
	}

	// Set refreshed state
	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *CaseTemplate) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {

	// Retrieve values from plan
	var plan CaseTemplateModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	createReq, err := plan.toAPIRequest()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Updating Case Template",
			"Could not create API request, unexpected error: "+err.Error(),
		)
		return
	}

	id := plan.ID.ValueString()

	updatedCaseTemplate, _, err := r.client.GetApi().UpdateCaseTemplate(ctx, id).CreateOrUpdateCaseTemplateRequest(createReq).Execute()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Updating Case Template",
			"Could not update entity in Udoma, unexpected error: "+getApiErrorMessage(err),
		)
		return
	}

	// update the tf struct with the new values
	if err := plan.fromAPI(updatedCaseTemplate); err != nil {
		resp.Diagnostics.AddError(
			"Error Updating Case Template",
			"Could not process API response, unexpected error: "+err.Error(),
		)
		return
	}

	plan.LastUpdated = types.StringValue(time.Now().Format(time.RFC850))

	// Set state to fully populated data
	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *CaseTemplate) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {

	// Retrieve values from state
	var state CaseTemplateModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	httpResp, err := r.client.GetApi().DeleteCaseTemplate(ctx, state.ID.ValueString()).Execute()
	if httpResp != nil && httpResp.StatusCode == 404 {
		// if resource is not found, we consider it already deleted
		return
	}
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Deleting Case Template",
			"Could not delete entity in Udoma, unexpected error: "+getApiErrorMessage(err),
		)
	}
}

func (r *CaseTemplate) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Retrieve import ID and save to id attribute
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (model *CaseTemplateModel) fromAPI(template *api.CaseTemplate) error {

	if template == nil {
		return fmt.Errorf("case template is nil")
	}

	model.ID = types.StringValue(template.Id)
	model.CreatedAt = types.Int64Value(template.CreatedAt)
	model.UpdatedAt = types.Int64Value(template.UpdatedAt)
	model.Name = types.StringValue(template.Name)
	model.NameExpression = omittableStringValue(template.NameExpression, model.NameExpression)
	model.Icon = omittableStringValue(template.Icon, model.Icon)
	model.IncludeAiPriorityAssessment = omittableBooleanValue(template.IncludeAiPriorityAssessment, model.IncludeAiPriorityAssessment)
	model.IncludeAiSummary = omittableBooleanValue(template.IncludeAiSummary, model.IncludeAiSummary)
	model.RequireEmailConfirmation = omittableBooleanValue(template.RequireEmailConfirmation, model.RequireEmailConfirmation)
	model.AiHint = omittableStringValue(template.AiHint, model.AiHint)
	model.Version = types.Int32PointerValue(template.Version)
	model.IsCatalogItem = types.BoolPointerValue(template.IsCatalogItem)

	model.Access = make([]types.String, len(template.Access))
	for i := range template.Access {
		model.Access[i] = types.StringValue(string(template.Access[i]))
	}

	if len(template.AdCategories) > 0 {
		model.AdCategories = make([]types.String, len(template.AdCategories))
		for i := range template.AdCategories {
			model.AdCategories[i] = types.StringValue(string(template.AdCategories[i]))
		}
	} else {
		if model.AdCategories != nil {
			model.AdCategories = make([]types.String, 0)
		}
	}

	if template.Label != nil {
		in := stringMapToValueMap(*template.Label)
		modelValue, diags := types.MapValue(types.StringType, in)
		if diags.HasError() {
			return fmt.Errorf("error converting label to map: %v", diags)
		}
		model.Label = modelValue
	}

	if template.Description != nil {
		in := stringMapToValueMap(*template.Description)
		modelValue, diags := types.MapValue(types.StringType, in)
		if diags.HasError() {
			return fmt.Errorf("error converting description to map: %v", diags)
		}
		model.Description = modelValue
	}

	if template.InfoText != nil {
		in := stringMapToValueMap(*template.InfoText)
		modelValue, diags := types.MapValue(types.StringType, in)
		if diags.HasError() {
			return fmt.Errorf("error converting info text to map: %v", diags)
		}
		model.InfoText = modelValue
	}

	if template.ConfirmationText != nil {
		in := stringMapToValueMap(*template.ConfirmationText)
		modelValue, diags := types.MapValue(types.StringType, in)
		if diags.HasError() {
			return fmt.Errorf("error converting confirmation text to map: %v", diags)
		}
		model.ConfirmationText = modelValue
	}

	customInputs, err := json.Marshal(template.CustomInputs)
	if err != nil {
		return fmt.Errorf("failed to marshal custom inputs: %w", err)
	}
	model.CustomInputs = tf.NewJsonObjectValue(string(customInputs))

	cfg := &CaseConfigModel{}
	isEmpty := cfg.fromApiResponse(template.Config)

	// handle default {} return from API
	if !isEmpty {
		model.Config = cfg
	}

	return nil
}

func (model *CaseTemplateModel) toAPIRequest() (api.CreateOrUpdateCaseTemplateRequest, error) {

	template := api.CreateOrUpdateCaseTemplateRequest{
		Name:                        model.Name.ValueString(),
		NameExpression:              model.NameExpression.ValueStringPointer(),
		Icon:                        model.Icon.ValueStringPointer(),
		IncludeAiPriorityAssessment: model.IncludeAiPriorityAssessment.ValueBoolPointer(),
		IncludeAiSummary:            model.IncludeAiSummary.ValueBoolPointer(),
		RequireEmailConfirmation:    model.RequireEmailConfirmation.ValueBoolPointer(),
		AiHint:                      model.AiHint.ValueStringPointer(),
		Version:                     model.Version.ValueInt32Pointer(),
	}

	if description := modelMapToStringMap(model.Description); len(description) > 0 {
		template.Description = &description
	}

	if label := modelMapToStringMap(model.Label); len(label) > 0 {
		template.Label = &label
	}

	if infoText := modelMapToStringMap(model.InfoText); len(infoText) > 0 {
		template.InfoText = &infoText
	}

	if confirmationText := modelMapToStringMap(model.ConfirmationText); len(confirmationText) > 0 {
		template.ConfirmationText = &confirmationText
	}

	template.Access = make([]api.CaseTemplateAccessibility, len(model.Access))
	for i := range model.Access {
		template.Access[i] = api.CaseTemplateAccessibility(model.Access[i].ValueString())
	}

	template.AdCategories = make([]api.CaseTemplateAdCategoryEnum, len(model.AdCategories))
	for i := range model.AdCategories {
		template.AdCategories[i] = api.CaseTemplateAdCategoryEnum(model.AdCategories[i].ValueString())
	}

	if !model.CustomInputs.IsNull() && !model.CustomInputs.IsUnknown() {
		if diag := model.CustomInputs.Unmarshal(&template.CustomInputs); diag.HasError() {
			return template, fmt.Errorf("failed to unmarshal custom inputs: %v", diag)
		}

		// update model
		customInputs, err := json.Marshal(template.CustomInputs)
		if err != nil {
			return template, fmt.Errorf("failed to marshal custom inputs: %w", err)
		}
		model.CustomInputs = tf.NewJsonObjectValue(string(customInputs))
	}

	if model.Config != nil {
		template.Config = model.Config.toApiRequest()
	}

	return template, nil
}
