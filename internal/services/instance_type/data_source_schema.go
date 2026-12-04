// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package instance_type

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ datasource.DataSourceWithConfigValidators = (*InstanceTypeDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required: true,
			},
			"region": schema.StringAttribute{
				Description: `Available values: "us-sva-2", "us-wdc-1".`,
				Required:    true,
				Validators: []validator.String{
					stringvalidator.OneOfCaseInsensitive("us-sva-2", "us-wdc-1"),
				},
			},
			"available": schema.BoolAttribute{
				Description: "Whether the region has room right now for a VM or NKS node of this Instance Type.\nCapacity changes as resources are created and deleted, so this is a hint: a\ncreate can still be refused for lack of resources.",
				Computed:    true,
			},
			"chipset": schema.StringAttribute{
				Computed: true,
			},
			"created_at": schema.StringAttribute{
				Description: "When the Instance Type was created.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"family": schema.StringAttribute{
				Computed: true,
			},
			"memory_gb": schema.Int64Attribute{
				Computed: true,
			},
			"network_bandwidth_gbps": schema.Float64Attribute{
				Description: "Network bandwidth in Gbps.",
				Computed:    true,
			},
			"series": schema.StringAttribute{
				Computed: true,
			},
			"updated_at": schema.StringAttribute{
				Description: "When the Instance Type was updated.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"vcpu": schema.Int64Attribute{
				Computed: true,
			},
		},
	}
}

func (d *InstanceTypeDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *InstanceTypeDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}
