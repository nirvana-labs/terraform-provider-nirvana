// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package compute_vm

import (
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/nirvana-labs/terraform-provider-nirvana/internal/apijson"
	"github.com/nirvana-labs/terraform-provider-nirvana/internal/customfield"
)

type ComputeVMModel struct {
	ID              types.String                                         `tfsdk:"id" json:"id,computed"`
	ProjectID       types.String                                         `tfsdk:"project_id" json:"project_id,required"`
	Region          types.String                                         `tfsdk:"region" json:"region,required"`
	SubnetID        types.String                                         `tfsdk:"subnet_id" json:"subnet_id,required"`
	BootVolume      *ComputeVMBootVolumeModel                            `tfsdk:"boot_volume" json:"boot_volume,required,no_refresh"`
	SSHKey          *ComputeVMSSHKeyModel                                `tfsdk:"ssh_key" json:"ssh_key,required,no_refresh"`
	OSImageName     types.String                                         `tfsdk:"os_image_name" json:"os_image_name,optional,no_refresh"`
	DataVolumes     *[]*ComputeVMDataVolumesModel                        `tfsdk:"data_volumes" json:"data_volumes,optional,no_refresh"`
	InstanceType    types.String                                         `tfsdk:"instance_type" json:"instance_type,required"`
	Name            types.String                                         `tfsdk:"name" json:"name,required"`
	PublicIPEnabled types.Bool                                           `tfsdk:"public_ip_enabled" json:"public_ip_enabled,required"`
	Tags            *[]types.String                                      `tfsdk:"tags" json:"tags,optional"`
	BootVolumeID    types.String                                         `tfsdk:"boot_volume_id" json:"boot_volume_id,computed"`
	CreatedAt       timetypes.RFC3339                                    `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	PrivateIP       types.String                                         `tfsdk:"private_ip" json:"private_ip,computed"`
	PublicIP        types.String                                         `tfsdk:"public_ip" json:"public_ip,computed"`
	Status          types.String                                         `tfsdk:"status" json:"status,computed"`
	UpdatedAt       timetypes.RFC3339                                    `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	VPCID           types.String                                         `tfsdk:"vpc_id" json:"vpc_id,computed"`
	VPCName         types.String                                         `tfsdk:"vpc_name" json:"vpc_name,computed"`
	DataVolumeIDs   customfield.List[types.String]                       `tfsdk:"data_volume_ids" json:"data_volume_ids,computed"`
	CPUConfig       customfield.NestedObject[ComputeVMCPUConfigModel]    `tfsdk:"cpu_config" json:"cpu_config,computed"`
	MemoryConfig    customfield.NestedObject[ComputeVMMemoryConfigModel] `tfsdk:"memory_config" json:"memory_config,computed"`
}

func (m ComputeVMModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m ComputeVMModel) MarshalJSONForUpdate(state ComputeVMModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}

type ComputeVMBootVolumeModel struct {
	Size             types.Int64     `tfsdk:"size" json:"size,required"`
	Type             types.String    `tfsdk:"type" json:"type,required"`
	SourceSnapshotID types.String    `tfsdk:"source_snapshot_id" json:"source_snapshot_id,optional"`
	Tags             *[]types.String `tfsdk:"tags" json:"tags,optional"`
}

type ComputeVMSSHKeyModel struct {
	PublicKey types.String `tfsdk:"public_key" json:"public_key,required"`
}

type ComputeVMDataVolumesModel struct {
	Name types.String    `tfsdk:"name" json:"name,required"`
	Size types.Int64     `tfsdk:"size" json:"size,required"`
	Type types.String    `tfsdk:"type" json:"type,required"`
	Tags *[]types.String `tfsdk:"tags" json:"tags,optional"`
}

type ComputeVMCPUConfigModel struct {
	Vcpu types.Int64 `tfsdk:"vcpu" json:"vcpu,computed"`
}

type ComputeVMMemoryConfigModel struct {
	Size types.Int64 `tfsdk:"size" json:"size,computed"`
}
