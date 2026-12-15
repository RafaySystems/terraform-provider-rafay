package resource_eks_cluster

import (
	"context"
	"log"

	"github.com/RafaySystems/terraform-provider-rafay/rafay"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	jsoniter "github.com/json-iterator/go"
)

func (v *ManagedNodegroupsValue) Flatten(ctx context.Context, in *rafay.ManagedNodeGroup, state ManagedNodegroupsValue) diag.Diagnostics {
	var diags, d diag.Diagnostics
	if in == nil {
		return diags
	}

	if in.Name != "" {
		v.Name = types.StringValue(in.Name)
	}
	if in.AMIFamily != "" {
		v.AmiFamily = types.StringValue(in.AMIFamily)
	}
	if in.DesiredCapacity != nil {
		v.DesiredCapacity = types.Int64Value(int64(*in.DesiredCapacity))
	}
	if in.DisableIMDSv1 != nil {
		v.DisableImdsv1 = types.BoolValue(*in.DisableIMDSv1)
	} else {
		v.DisableImdsv1 = types.BoolValue(false)
	}
	if in.DisablePodIMDS != nil {
		v.DisablePodsImds = types.BoolValue(*in.DisablePodIMDS)
	} else {
		v.DisablePodsImds = types.BoolValue(false)
	}
	if in.EFAEnabled != nil {
		v.EfaEnabled = types.BoolValue(*in.EFAEnabled)
	} else {
		v.EfaEnabled = types.BoolValue(false)
	}
	if in.InstanceType != "" {
		v.InstanceType = types.StringValue(in.InstanceType)
	}
	if in.MaxPodsPerNode != nil {
		v.MaxPodsPerNode = types.Int64Value(int64(*in.MaxPodsPerNode))
	}
	if in.MaxSize != nil {
		v.MaxSize = types.Int64Value(int64(*in.MaxSize))
	}
	if in.MinSize != nil {
		v.MinSize = types.Int64Value(int64(*in.MinSize))
	}
	if in.PrivateNetworking != nil {
		v.PrivateNetworking = types.BoolValue(*in.PrivateNetworking)
	}
	if in.Version != "" {
		v.Version = types.StringValue(in.Version)
	}
	if in.VolumeIOPS != nil && *in.VolumeIOPS > 0 {
		v.VolumeIops = types.Int64Value(int64(*in.VolumeIOPS))
	}
	if in.VolumeSize != nil {
		v.VolumeSize = types.Int64Value(int64(*in.VolumeSize))
	}
	if in.VolumeThroughput != nil {
		v.VolumeThroughput = types.Int64Value(int64(*in.VolumeThroughput))
	}
	if in.VolumeType != "" {
		v.VolumeType = types.StringValue(in.VolumeType)
	}
	if in.EBSOptimized != nil {
		v.EbsOptimized = types.BoolValue(*in.EBSOptimized)
	} else {
		v.EbsOptimized = types.BoolValue(false)
	}
	if in.VolumeName != "" {
		v.VolumeName = types.StringValue(in.VolumeName)
	}
	if in.VolumeEncrypted != nil {
		v.VolumeEncrypted = types.BoolValue(*in.VolumeEncrypted)
	} else {
		v.VolumeEncrypted = types.BoolValue(false)
	}
	if in.VolumeKmsKeyID != "" {
		v.VolumeKmsKeyId = types.StringValue(in.VolumeKmsKeyID)
	}
	if in.OverrideBootstrapCommand != "" {
		v.OverrideBootstrapCommand = types.StringValue(in.OverrideBootstrapCommand)
	}

	preBootstrapCommands := types.ListNull(types.StringType)
	if len(in.PreBootstrapCommands) > 0 {
		pbElements := []attr.Value{}
		for _, pb := range in.PreBootstrapCommands {
			pbElements = append(pbElements, types.StringValue(pb))
		}
		preBootstrapCommands, d = types.ListValue(types.StringType, pbElements)
		diags = append(diags, d...)
	}
	v.PreBootstrapCommands = preBootstrapCommands

	asgSuspendProcesses := types.ListNull(types.StringType)
	if len(in.ASGSuspendProcesses) > 0 {
		aspElements := []attr.Value{}
		for _, asp := range flattenStringListWithStateOrder(in.ASGSuspendProcesses, state.AsgSuspendProcesses) {
			aspElements = append(aspElements, types.StringValue(asp))
		}
		asgSuspendProcesses, d = types.ListValue(types.StringType, aspElements)
		diags = append(diags, d...)
	}
	v.AsgSuspendProcesses = asgSuspendProcesses

	if in.EnableDetailedMonitoring != nil {
		v.EnableDetailedMonitoring = types.BoolPointerValue(in.EnableDetailedMonitoring)
	} else {
		v.EnableDetailedMonitoring = types.BoolValue(false)
	}

	availabilityZones := types.ListNull(types.StringType)
	if len(in.AvailabilityZones) > 0 {
		azElements := []attr.Value{}
		for _, az := range in.AvailabilityZones {
			azElements = append(azElements, types.StringValue(az))
		}
		availabilityZones, d = types.ListValue(types.StringType, azElements)
		diags = append(diags, d...)
	}
	v.AvailabilityZones = availabilityZones

	if len(in.Subnets) > 0 {
		snElements := []attr.Value{}
		for _, sn := range in.Subnets {
			snElements = append(snElements, types.StringValue(sn))
		}
		v.Subnets, d = types.SetValue(types.StringType, snElements)
		diags = append(diags, d...)
	} else {
		v.Subnets = types.SetNull(types.StringType)
	}

	if in.InstancePrefix != "" {
		v.InstancePrefix = types.StringValue(in.InstancePrefix)
	}
	if in.InstanceName != "" {
		v.InstanceName = types.StringValue(in.InstanceName)
	}

	lbsMap := nullOrEmptyMapFromState(state.Labels, types.StringType)
	if len(in.Labels) != 0 {
		lbs := map[string]attr.Value{}
		for key, val := range in.Labels {
			lbs[key] = types.StringValue(val)
		}
		lbsMap, d = types.MapValue(types.StringType, lbs)
		diags = append(diags, d...)
	}
	v.Labels = lbsMap

	tagMap := types.MapNull(types.StringType)
	if len(in.Tags) != 0 {
		tag := map[string]attr.Value{}
		for key, val := range in.Tags {
			tag[key] = types.StringValue(val)
		}
		tagMap, d = types.MapValue(types.StringType, tag)
		diags = append(diags, d...)
	}
	v.Tags = tagMap

	if in.AMI != "" {
		v.Ami = types.StringValue(in.AMI)
	}
	if in.Spot != nil {
		v.Spot = types.BoolPointerValue(in.Spot)
	} else {
		v.Spot = types.BoolValue(false)
	}

	instanceTypes := types.ListNull(types.StringType)
	if len(in.InstanceTypes) > 0 {
		instanceTypesList := []attr.Value{}
		for _, val := range in.InstanceTypes {
			instanceTypesList = append(instanceTypesList, types.StringValue(val))
		}
		instanceTypes, d = types.ListValue(types.StringType, instanceTypesList)
		diags = append(diags, d...)
	}
	v.InstanceTypes = instanceTypes

	if in.IAM != nil {
		// get state iam
		stIams := make([]Iam4Value, 0, len(state.Iam4.Elements()))
		if !state.Iam4.IsNull() {
			d = state.Iam4.ElementsAs(ctx, &stIams, false)
			diags = append(diags, d...)
		}

		stIam := Iam4Value{}
		if len(stIams) > 0 {
			stIam = stIams[0]
		}

		iam := NewIam4ValueNull()
		d = iam.Flatten(ctx, in.IAM, stIam)
		diags = append(diags, d...)
		iamElements := []attr.Value{iam}
		v.Iam4, d = types.ListValue(Iam4Value{}.Type(ctx), iamElements)
		diags = append(diags, d...)
	} else {
		v.Iam4 = types.ListNull(Iam4Value{}.Type(ctx))
	}

	if in.SSH != nil {
		ssh := NewSsh4ValueNull()
		d = ssh.Flatten(ctx, in.SSH)
		diags = append(diags, d...)
		v.Ssh4, d = types.ListValue(Ssh4Value{}.Type(ctx), []attr.Value{ssh})
		diags = append(diags, d...)
	} else {
		v.Ssh4 = types.ListNull(Ssh4Value{}.Type(ctx))
	}

	if in.Placement != nil {
		placement := NewPlacement4ValueNull()
		d = placement.Flatten(ctx, in.Placement)
		diags = append(diags, d...)
		v.Placement4, d = types.ListValue(Placement4Value{}.Type(ctx), []attr.Value{placement})
		diags = append(diags, d...)
	} else {
		v.Placement4 = types.ListNull(Placement4Value{}.Type(ctx))
	}

	if in.InstanceSelector != nil {
		instanceSel := NewInstanceSelector4ValueNull()
		d = instanceSel.Flatten(ctx, in.InstanceSelector)
		diags = append(diags, d...)
		v.InstanceSelector4, d = types.ListValue(InstanceSelector4Value{}.Type(ctx), []attr.Value{instanceSel})
		diags = append(diags, d...)
	} else {
		v.InstanceSelector4 = types.ListNull(InstanceSelector4Value{}.Type(ctx))
	}

	if in.Bottlerocket != nil {
		bottlerkt := NewBottleRocket4ValueNull()
		d = bottlerkt.Flatten(ctx, in.Bottlerocket)
		diags = append(diags, d...)
		v.BottleRocket4, d = types.ListValue(BottleRocket4Value{}.Type(ctx), []attr.Value{bottlerkt})
		diags = append(diags, d...)
	} else {
		v.BottleRocket4 = types.ListNull(BottleRocket4Value{}.Type(ctx))
	}

	taints := nullOrEmptySetFromState(state.Taints4, Taints4Value{}.Type(ctx))
	if len(in.Taints) > 0 {
		stTaints := []Taints4Value{}
		if !state.Taints4.IsNull() {
			for _, sT := range state.Taints4.Elements() {
				stTaints = append(stTaints, sT.(Taints4Value))
			}
		}

		taintsList := []attr.Value{}
		for _, val := range in.Taints {
			k := val.Key
			e := val.Effect
			var stTaint Taints4Value
			for _, stT := range stTaints {
				if !stT.IsNull() && !stT.Key.IsNull() && !stT.Effect.IsNull() &&
					getStringValue(stT.Key) == k && getStringValue(stT.Effect) == e {
					stTaint = stT
					break
				}
			}

			taint := NewTaints4ValueNull()
			d = taint.Flatten(ctx, val, stTaint)
			diags = append(diags, d...)
			taintsList = append(taintsList, taint)
		}
		taints, d = types.SetValue(Taints4Value{}.Type(ctx), taintsList)
		diags = append(diags, d...)
	}
	v.Taints4 = taints

	if in.UpdateConfig != nil {
		updateConfig := NewUpdateConfig4ValueNull()
		d = updateConfig.Flatten(ctx, in.UpdateConfig)
		diags = append(diags, d...)
		v.UpdateConfig4, d = types.ListValue(UpdateConfig4Value{}.Type(ctx), []attr.Value{updateConfig})
		diags = append(diags, d...)
	} else {
		v.UpdateConfig4 = types.ListNull(UpdateConfig4Value{}.Type(ctx))
	}

	if in.SecurityGroups != nil {
		secGroup := NewSecurityGroups4ValueNull()
		d = secGroup.Flatten(ctx, in.SecurityGroups)
		diags = append(diags, d...)
		v.SecurityGroups4, d = types.ListValue(SecurityGroups4Value{}.Type(ctx), []attr.Value{secGroup})
		diags = append(diags, d...)
	} else {
		v.SecurityGroups4 = types.ListNull(SecurityGroups4Value{}.Type(ctx))
	}

	if in.LaunchTemplate != nil {
		launchTemplate := NewLaunchTemplate4ValueNull()
		d = launchTemplate.Flatten(ctx, in.LaunchTemplate)
		diags = append(diags, d...)
		v.LaunchTemplate4, d = types.ListValue(LaunchTemplate4Value{}.Type(ctx), []attr.Value{launchTemplate})
		diags = append(diags, d...)
	} else {
		v.LaunchTemplate4 = types.ListNull(LaunchTemplate4Value{}.Type(ctx))
	}

	if in.NodeRepairConfig != nil {
		nodeRepairConfig := NewNodeRepairConfig4ValueNull()
		d = nodeRepairConfig.Flatten(ctx, in.NodeRepairConfig)
		diags = append(diags, d...)
		v.NodeRepairConfig4, d = types.ListValue(NodeRepairConfig4Value{}.Type(ctx), []attr.Value{nodeRepairConfig})
		diags = append(diags, d...)
	} else {
		v.NodeRepairConfig4 = types.ListNull(NodeRepairConfig4Value{}.Type(ctx))
	}

	v.state = attr.ValueStateKnown
	return diags
}

func (v *UpdateConfig4Value) Flatten(ctx context.Context, in *rafay.NodeGroupUpdateConfig) diag.Diagnostics {
	var diags diag.Diagnostics
	if in == nil {
		return diags
	}

	if in.MaxUnavailable != nil {
		v.MaxUnavailable = types.Int64Value(int64(*in.MaxUnavailable))
	}
	if in.MaxUnavailablePercentage != nil {
		v.MaxUnavailablePercentage = types.Int64Value(int64(*in.MaxUnavailablePercentage))
	}

	v.state = attr.ValueStateKnown
	return diags
}

func (v *Taints4Value) Flatten(ctx context.Context, in rafay.NodeGroupTaint, state Taints4Value) diag.Diagnostics {
	var diags diag.Diagnostics

	if in.Key != "" {
		v.Key = types.StringValue(in.Key)
	}
	if in.Value != "" {
		v.Value = types.StringValue(in.Value)
	} else {
		// hack: API can not differenciate nil and zero value of Value field. This is to avoid unnecessary diffs.
		if !state.IsNull() && !state.Value.IsNull() {
			v.Value = state.Value
		}
	}
	if in.Effect != "" {
		v.Effect = types.StringValue(in.Effect)
	}

	v.state = attr.ValueStateKnown
	return diags
}

func (v *BottleRocket4Value) Flatten(ctx context.Context, in *rafay.NodeGroupBottlerocket) diag.Diagnostics {
	var diags diag.Diagnostics

	if in.EnableAdminContainer != nil {
		v.EnableAdminContainer = types.BoolPointerValue(in.EnableAdminContainer)
	}

	if len(in.Settings) > 0 {
		var json2 = jsoniter.ConfigCompatibleWithStandardLibrary
		jsonStr, err := json2.Marshal(in.Settings)
		if err != nil {
			diags.AddError("Bottle rocket marshal error", err.Error())
		}
		v.Settings = types.StringValue(string(jsonStr))
	}

	v.state = attr.ValueStateKnown
	return diags
}

func (v *InstanceSelector4Value) Flatten(ctx context.Context, in *rafay.InstanceSelector) diag.Diagnostics {
	var diags diag.Diagnostics

	if in.VCPUs != nil {
		v.Vcpus = types.Int64Value(int64(*in.VCPUs))
	}
	if in.Memory != "" {
		v.Memory = types.StringValue(in.Memory)
	}
	if in.GPUs != nil {
		v.Gpus = types.Int64Value(int64(*in.GPUs))
	}
	if in.CPUArchitecture != "" {
		v.CpuArchitecture = types.StringValue(in.CPUArchitecture)
	}

	v.state = attr.ValueStateKnown
	return diags
}

func (v *Placement4Value) Flatten(ctx context.Context, in *rafay.Placement) diag.Diagnostics {
	var diags diag.Diagnostics

	if in.GroupName != "" {
		v.Group = types.StringValue(in.GroupName)
	}

	v.state = attr.ValueStateKnown
	return diags
}

func (v *Ssh4Value) Flatten(ctx context.Context, in *rafay.NodeGroupSSH) diag.Diagnostics {
	var diags, d diag.Diagnostics

	if in.Allow != nil {
		v.Allow = types.BoolPointerValue(in.Allow)
	}
	if in.PublicKeyPath != "" {
		v.PublicKey = types.StringValue(in.PublicKeyPath)
	}
	if in.PublicKeyName != "" {
		v.PublicKeyName = types.StringValue(in.PublicKeyName)
	}

	sourceSecurityGroupIds := types.ListNull(types.StringType)
	if len(in.SourceSecurityGroupIDs) > 0 {
		ids := []attr.Value{}
		for _, id := range in.SourceSecurityGroupIDs {
			ids = append(ids, types.StringValue(id))
		}
		sourceSecurityGroupIds, d = types.ListValue(types.StringType, ids)
		diags = append(diags, d...)
	}
	v.SourceSecurityGroupIds = sourceSecurityGroupIds

	if in.EnableSSM != nil {
		v.EnableSsm = types.BoolPointerValue(in.EnableSSM)
	}

	v.state = attr.ValueStateKnown
	return diags
}

func (v *Iam4Value) Flatten(ctx context.Context, in *rafay.NodeGroupIAM, state Iam4Value) diag.Diagnostics {
	var diags, d diag.Diagnostics
	if in == nil {
		return diags
	}

	var isPolicyV1, isPolicyV2 bool
	if !state.IsNull() && !state.AttachPolicyV2.IsNull() && !state.AttachPolicyV2.IsUnknown() &&
		getStringValue(state.AttachPolicyV2) != "" {
		isPolicyV2 = true
	}
	if !state.IsNull() && !state.AttachPolicy4.IsNull() && !state.AttachPolicy4.IsUnknown() {
		isPolicyV1 = true
	}

	if in.AttachPolicy != nil {
		if isPolicyV1 && !isPolicyV2 {
			attachPolicy := NewAttachPolicy4ValueNull()
			d = attachPolicy.Flatten(ctx, in.AttachPolicy)
			diags = append(diags, d...)
			v.AttachPolicy4, d = types.SetValue(AttachPolicy4Value{}.Type(ctx), []attr.Value{attachPolicy})
			diags = append(diags, d...)

			v.AttachPolicyV2 = types.StringNull()
		} else {
			var json2 = jsoniter.ConfigCompatibleWithStandardLibrary
			jsonBytes, err := json2.Marshal(in.AttachPolicy)
			if err != nil {
				diags.AddError("Attach Policy Marshal Error", err.Error())
			}
			v.AttachPolicyV2 = types.StringValue(string(jsonBytes))

			v.AttachPolicy4 = types.SetNull(AttachPolicy4Value{}.Type(ctx))
		}
	} else {
		v.AttachPolicy4 = types.SetNull(AttachPolicy4Value{}.Type(ctx))
		v.AttachPolicyV2 = types.StringNull()
	}

	attachPolicyArns := types.SetNull(types.StringType)
	if len(in.AttachPolicyARNs) > 0 {
		arns := []attr.Value{}
		for _, arn := range in.AttachPolicyARNs {
			arns = append(arns, types.StringValue(arn))
		}
		attachPolicyArns, d = types.SetValue(types.StringType, arns)
		diags = append(diags, d...)
	}
	v.AttachPolicyArns = attachPolicyArns

	if in.InstanceProfileARN != "" {
		v.InstanceProfileArn = types.StringValue(in.InstanceProfileARN)
	}
	if in.InstanceRoleARN != "" {
		v.InstanceRoleArn = types.StringValue(in.InstanceRoleARN)
	}
	if in.InstanceRoleName != "" {
		v.InstanceRoleName = types.StringValue(in.InstanceRoleName)
	}
	if in.InstanceRolePermissionsBoundary != "" {
		v.InstanceRolePermissionBoundary = types.StringValue(in.InstanceRolePermissionsBoundary)
	}

	if in.WithAddonPolicies != nil {
		addonPolicies := NewIamNodeGroupWithAddonPolicies4ValueNull()
		d = addonPolicies.Flatten(ctx, in.WithAddonPolicies)
		diags = append(diags, d...)
		addonPoliciesElements := []attr.Value{addonPolicies}
		v.IamNodeGroupWithAddonPolicies4, d = types.ListValue(IamNodeGroupWithAddonPolicies4Value{}.Type(ctx), addonPoliciesElements)
		diags = append(diags, d...)
	} else {
		v.IamNodeGroupWithAddonPolicies4 = types.ListNull(IamNodeGroupWithAddonPolicies4Value{}.Type(ctx))
	}

	v.state = attr.ValueStateKnown
	return diags
}

func (v *AttachPolicy4Value) Flatten(ctx context.Context, in *rafay.InlineDocument) diag.Diagnostics {
	var diags, d diag.Diagnostics
	if in == nil {
		return diags
	}

	if in.Version != "" {
		v.Version = types.StringValue(in.Version)
	}
	if in.Id != "" {
		v.Id = types.StringValue(in.Id)
	}

	statement4 := types.SetNull(Statement4Value{}.Type(ctx))
	if len(in.Statement) > 0 {
		stms := []attr.Value{}
		for _, stm := range in.Statement {
			sv := NewStatement4ValueNull()
			d = sv.Flatten(ctx, stm)
			diags = append(diags, d...)
			stms = append(stms, sv)
		}
		statement4, d = types.SetValue(Statement4Value{}.Type(ctx), stms)
		diags = append(diags, d...)
	}
	v.Statement4 = statement4

	v.state = attr.ValueStateKnown
	return diags
}

func (v *Statement4Value) Flatten(ctx context.Context, in rafay.InlineStatement) diag.Diagnostics {
	var diags, d diag.Diagnostics

	if len(in.Effect) > 0 {
		v.Effect = types.StringValue(in.Effect)
	}
	if len(in.Sid) > 0 {
		v.Sid = types.StringValue(in.Sid)
	}
	if in.Action != nil && len(in.Action.([]interface{})) > 0 {
		actEle := []attr.Value{}
		for _, act := range in.Action.([]interface{}) {
			actEle = append(actEle, types.StringValue(act.(string)))
		}
		v.Action, d = types.SetValue(types.StringType, actEle)
		diags = append(diags, d...)
	} else {
		v.Action = types.SetNull(types.StringType)
	}
	if in.NotAction != nil && len(in.NotAction.([]interface{})) > 0 {
		naEle := []attr.Value{}
		for _, na := range in.NotAction.([]interface{}) {
			naEle = append(naEle, types.StringValue(na.(string)))
		}
		v.NotAction, d = types.SetValue(types.StringType, naEle)
		diags = append(diags, d...)
	} else {
		v.NotAction = types.SetNull(types.StringType)
	}
	if len(in.Resource.(string)) > 0 {
		v.Resource = types.StringValue(in.Resource.(string))
	}
	if in.NotResource != nil && len(in.NotResource.([]interface{})) > 0 {
		nrEle := []attr.Value{}
		for _, nr := range in.NotResource.([]interface{}) {
			nrEle = append(nrEle, types.StringValue(nr.(string)))
		}
		v.NotResource, d = types.SetValue(types.StringType, nrEle)
		diags = append(diags, d...)
	} else {
		v.NotResource = types.SetNull(types.StringType)
	}

	if len(in.Condition) > 0 {
		var json2 = jsoniter.ConfigCompatibleWithStandardLibrary
		jsonStr, err := json2.Marshal(in.Condition)
		if err != nil {
			diags.AddError("condition marshal error", err.Error())
		}
		v.Condition = types.StringValue(string(jsonStr))
	}

	if len(in.Principal) > 0 {
		var json2 = jsoniter.ConfigCompatibleWithStandardLibrary
		jsonStr, err := json2.Marshal(in.Principal)
		if err != nil {
			log.Println("attach policy marshal err:", err)
		}
		v.Principal = types.StringValue(string(jsonStr))

	}

	if len(in.NotPrincipal) > 0 {
		var json2 = jsoniter.ConfigCompatibleWithStandardLibrary
		jsonStr, err := json2.Marshal(in.NotPrincipal)
		if err != nil {
			log.Println("attach policy marshal err:", err)
		}
		v.NotPrincipal = types.StringValue(string(jsonStr))
	}

	v.state = attr.ValueStateKnown
	return diags
}

func (v *IamNodeGroupWithAddonPolicies4Value) Flatten(ctx context.Context, in *rafay.NodeGroupIAMAddonPolicies) diag.Diagnostics {
	var diags diag.Diagnostics
	if in == nil {
		return diags
	}

	if in.AWSLoadBalancerController != nil {
		v.AlbIngress = types.BoolPointerValue(in.AWSLoadBalancerController)
	} else {
		v.AlbIngress = types.BoolValue(false)
	}
	if in.AppMesh != nil {
		v.AppMesh = types.BoolPointerValue(in.AppMesh)
	} else {
		v.AppMesh = types.BoolValue(false)
	}
	if in.AppMeshPreview != nil {
		v.AppMeshReview = types.BoolPointerValue(in.AppMeshPreview)
	} else {
		v.AppMeshReview = types.BoolValue(false)
	}
	if in.AutoScaler != nil {
		v.AutoScaler = types.BoolPointerValue(in.AutoScaler)
	} else {
		v.AutoScaler = types.BoolValue(true)
	}
	if in.CertManager != nil {
		v.CertManager = types.BoolPointerValue(in.CertManager)
	} else {
		v.CertManager = types.BoolValue(false)
	}
	if in.CloudWatch != nil {
		v.CloudWatch = types.BoolPointerValue(in.CloudWatch)
	} else {
		v.CloudWatch = types.BoolValue(false)
	}
	if in.EBS != nil {
		v.Ebs = types.BoolPointerValue(in.EBS)
	} else {
		v.Ebs = types.BoolValue(false)
	}
	if in.EFS != nil {
		v.Efs = types.BoolPointerValue(in.EFS)
	} else {
		v.Efs = types.BoolValue(false)
	}
	if in.ExternalDNS != nil {
		v.ExternalDns = types.BoolPointerValue(in.ExternalDNS)
	} else {
		v.ExternalDns = types.BoolValue(false)
	}
	if in.FSX != nil {
		v.Fsx = types.BoolPointerValue(in.FSX)
	} else {
		v.Fsx = types.BoolValue(false)
	}
	if in.ImageBuilder != nil {
		v.ImageBuilder = types.BoolPointerValue(in.ImageBuilder)
	} else {
		v.ImageBuilder = types.BoolValue(true)
	}
	if in.XRay != nil {
		v.Xray = types.BoolPointerValue(in.XRay)
	} else {
		v.Xray = types.BoolValue(false)
	}

	v.state = attr.ValueStateKnown
	return diags
}

func (v *LaunchTemplate4Value) Flatten(ctx context.Context, in *rafay.LaunchTemplate) diag.Diagnostics {
	var diags diag.Diagnostics
	if in == nil {
		return diags
	}

	if in.ID != "" {
		v.Id = types.StringValue(in.ID)
	}
	if in.Version != "" {
		v.Version = types.StringValue(in.Version)
	}

	v.state = attr.ValueStateKnown
	return diags
}

func (v *SecurityGroups4Value) Flatten(ctx context.Context, in *rafay.NodeGroupSGs) diag.Diagnostics {
	var diags, d diag.Diagnostics
	if in == nil {
		return diags
	}

	if in.WithShared != nil {
		v.WithShared = types.BoolPointerValue(in.WithShared)
	}
	if in.WithLocal != nil {
		v.WithLocal = types.BoolPointerValue(in.WithLocal)
	}

	if len(in.AttachIDs) > 0 {
		aidsElements := []attr.Value{}
		for _, aid := range in.AttachIDs {
			aidsElements = append(aidsElements, types.StringValue(aid))
		}
		v.AttachIds, d = types.ListValue(types.StringType, aidsElements)
		diags = append(diags, d...)
	} else {
		v.AttachIds = types.ListNull(types.StringType)
	}

	v.state = attr.ValueStateKnown
	return diags
}

func (v *NodeRepairConfig4Value) Flatten(ctx context.Context, in *rafay.NodeRepairConfig) diag.Diagnostics {
	var diags diag.Diagnostics
	if in == nil {
		return diags
	}

	if in.Enabled != nil {
		v.Enabled = types.BoolPointerValue(in.Enabled)
	}
	if in.MaxUnhealthyNodeThresholdPercentage != nil {
		v.MaxUnhealthyNodeThresholdPercentage = types.Int64Value(int64(*in.MaxUnhealthyNodeThresholdPercentage))
	}
	if in.MaxUnhealthyNodeThresholdCount != nil {
		v.MaxUnhealthyNodeThresholdCount = types.Int64Value(int64(*in.MaxUnhealthyNodeThresholdCount))
	}
	if in.MaxParallelNodesRepairedPercentage != nil {
		v.MaxParallelNodesRepairedPercentage = types.Int64Value(int64(*in.MaxParallelNodesRepairedPercentage))
	}
	if in.MaxParallelNodesRepairedCount != nil {
		v.MaxParallelNodesRepairedCount = types.Int64Value(int64(*in.MaxParallelNodesRepairedCount))
	}
	if len(in.NodeRepairConfigOverrides) > 0 {
		elems := make([]attr.Value, 0, len(in.NodeRepairConfigOverrides))
		for _, o := range in.NodeRepairConfigOverrides {
			ov := NodeRepairConfigOverridesValue{
				NodeMonitoringCondition: types.StringValue(o.NodeMonitoringCondition),
				NodeUnhealthyReason:     types.StringValue(o.NodeUnhealthyReason),
				MinRepairWaitTimeMins:   types.Int64Value(int64(o.MinRepairWaitTimeMins)),
				RepairAction:            types.StringValue(o.RepairAction),
				state:                   attr.ValueStateKnown,
			}
			elems = append(elems, ov)
		}
		var d diag.Diagnostics
		v.NodeRepairConfigOverrides, d = types.ListValue(NodeRepairConfigOverridesValue{}.Type(ctx), elems)
		diags = append(diags, d...)
	} else {
		v.NodeRepairConfigOverrides = types.ListNull(NodeRepairConfigOverridesValue{}.Type(ctx))
	}

	v.state = attr.ValueStateKnown
	return diags
}
