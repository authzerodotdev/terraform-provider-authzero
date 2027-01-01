package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"authzero.dev/terraform-provider-authzero/internal/api"
)

const (
	shortestRetention = 90
	longestRetention  = 3650
)

type auditLog struct{ connected }

func newAuditLog() resource.Resource { return &auditLog{} }

type auditLogModel struct {
	Application   types.String `tfsdk:"application"`
	RetentionDays types.Int64  `tfsdk:"retention_days"`
}

func (*auditLog) Metadata(_ context.Context, _ resource.MetadataRequest, res *resource.MetadataResponse) {
	res.TypeName = "authzero_audit_log"
}

func (*auditLog) Schema(_ context.Context, _ resource.SchemaRequest, res *resource.SchemaResponse) {
	res.Schema = schema.Schema{
		MarkdownDescription: "How long the audit log of an application is kept. An application always has the log, so there is one resource for each application, and destroying it changes nothing.",
		Attributes: map[string]schema.Attribute{
			"application": applicationAttribute(),
			"retention_days": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "How many days a record is kept, from 90 to 3650. An application starts with 400. A shorter time counts after 7 days, and until then the old value takes it back.",
				Validators:          []validator.Int64{int64validator.Between(shortestRetention, longestRetention)},
			},
		},
	}
}

func (*auditLog) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, res *resource.ModifyPlanResponse) {
	if ends(ctx, req, res) {
		res.Diagnostics.AddWarning("The audit log stays as it is", "An application always has it. Terraform only stops managing how long it is kept.")
	}
}

func (l *auditLog) change(ctx context.Context, plan auditLogModel, diags *diag.Diagnostics) auditLogModel {
	if _, err := l.client.ChangeAuditLog(ctx, plan.Application.ValueString(), api.AuditLogChanges{RetentionDays: plan.RetentionDays.ValueInt64()}); err != nil {
		diags.AddError(failed, err.Error())
	}
	return plan
}

func (l *auditLog) Create(ctx context.Context, req resource.CreateRequest, res *resource.CreateResponse) {
	var plan auditLogModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if made := l.change(ctx, plan, &res.Diagnostics); !res.Diagnostics.HasError() {
		res.Diagnostics.Append(res.State.Set(ctx, made)...)
	}
}

func (l *auditLog) Update(ctx context.Context, req resource.UpdateRequest, res *resource.UpdateResponse) {
	var plan auditLogModel
	res.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if now := l.change(ctx, plan, &res.Diagnostics); !res.Diagnostics.HasError() {
		res.Diagnostics.Append(res.State.Set(ctx, now)...)
	}
}

func (l *auditLog) Read(ctx context.Context, req resource.ReadRequest, res *resource.ReadResponse) {
	var application types.String
	res.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("application"), &application)...)
	if res.Diagnostics.HasError() {
		return
	}
	now, err := l.client.AuditLog(ctx, application.ValueString())
	if err != nil {
		res.Diagnostics.AddError(failed, err.Error())
		return
	}
	res.Diagnostics.Append(res.State.Set(ctx, auditLogModel{Application: application, RetentionDays: types.Int64Value(now.Wanted())})...)
}

func (*auditLog) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}

func (*auditLog) ImportState(ctx context.Context, req resource.ImportStateRequest, res *resource.ImportStateResponse) {
	importApplication(ctx, req, res)
}
