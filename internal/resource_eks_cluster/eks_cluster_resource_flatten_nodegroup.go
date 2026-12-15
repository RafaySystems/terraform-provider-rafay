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

func (v *NodeGroupsValue) Flatten(ctx context.Context, in *rafay.NodeGroup, state NodeGroupsValue) diag.Diagnostics {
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
		v.DisableImdsv1 = types.BoolPointerValue(in.DisableIMDSv1)
	} else {
		v.DisableImdsv1 = types.BoolValue(false)
	}
	if in.DisablePodIMDS != nil {
		v.DisablePodsImds = types.BoolPointerValue(in.DisablePodIMDS)
	} else {
		v.DisablePodsImds = types.BoolValue(false)
	}
	if in.EFAEnabled != nil {
		v.EfaEnabled = types.BoolPointerValue(in.EFAEnabled)
	} else {
		v.EfaEnabled = types.BoolValue(false)
	}
	if in.InstanceType != "" {
		v.InstanceType = types.StringValue(in.InstanceType)
	}

	if in.MaxPodsPerNode != 0 {
		v.MaxPodsPerNode = types.Int64Value(int64(in.MaxPodsPerNode))
	} else {
		// API cannot distinguish unset vs zero for MaxPodsPerNode (plain int).
		// After RC-51061 removed the schema default of 0, writing Int64Value(0)
		// into null state caused permanent day-2 drift: max_pods_per_node = 0 -> null.
		// Prefer prior state when set; otherwise keep null (RC-53416 / RC-49867).
		if !state.IsNull() && !state.MaxPodsPerNode.IsNull() {
			v.MaxPodsPerNode = state.MaxPodsPerNode
		} else {
			v.MaxPodsPerNode = types.Int64Null()
		}
	}

	if in.MaxSize != nil {
		v.MaxSize = types.Int64Value(int64(*in.MaxSize))
	}
	if in.MinSize != nil {
		v.MinSize = types.Int64Value(int64(*in.MinSize))
	}
	if in.PrivateNetworking != nil {
		v.PrivateNetworking = types.BoolPointerValue(in.PrivateNetworking)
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
	if in.ClusterDNS != "" {
		v.ClusterDns = types.StringValue(in.ClusterDNS)
	}
	if in.EBSOptimized != nil {
		v.EbsOptimized = types.BoolPointerValue(in.EBSOptimized)
	} else {
		v.EbsOptimized = types.BoolValue(false)
	}

	if in.VolumeName != "" {
		v.VolumeName = types.StringValue(in.VolumeName)
	}
	if in.VolumeEncrypted != nil {
		v.VolumeEncrypted = types.BoolPointerValue(in.VolumeEncrypted)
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

	asgSuspendProcess := types.ListNull(types.StringType)
	if len(in.ASGSuspendProcesses) > 0 {
		aspElements := []attr.Value{}
		for _, asp := range flattenStringListWithStateOrder(in.ASGSuspendProcesses, state.AsgSuspendProcesses) {
			aspElements = append(aspElements, types.StringValue(asp))
		}
		asgSuspendProcess, d = types.ListValue(types.StringType, aspElements)
		diags = append(diags, d...)
	}
	v.AsgSuspendProcesses = asgSuspendProcess

	targetGroupArns := types.ListNull(types.StringType)
	if len(in.TargetGroupARNs) > 0 {
		tgaElements := []attr.Value{}
		for _, tga := range in.TargetGroupARNs {
			tgaElements = append(tgaElements, types.StringValue(tga))
		}
		targetGroupArns, d = types.ListValue(types.StringType, tgaElements)
		diags = append(diags, d...)
	}
	v.TargetGroupArns = targetGroupArns

	classicLoadBalancerNames := types.ListNull(types.StringType)
	if len(in.ClassicLoadBalancerNames) > 0 {
		clbElements := []attr.Value{}
		for _, clb := range in.ClassicLoadBalancerNames {
			clbElements = append(clbElements, types.StringValue(clb))
		}
		classicLoadBalancerNames, d = types.ListValue(types.StringType, clbElements)
		diags = append(diags, d...)
	}
	v.ClassicLoadBalancerNames = classicLoadBalancerNames

	if in.CPUCredits != "" {
		v.CpuCredits = types.StringValue(in.CPUCredits)
	}
	if in.EnableDetailedMonitoring != nil {
		v.EnableDetailedMonitoring = types.BoolPointerValue(in.EnableDetailedMonitoring)
	} else {
		v.EnableDetailedMonitoring = types.BoolValue(false)
	}
	if in.InstanceType != "" {
		v.InstanceType = types.StringValue(in.InstanceType)
	}

	availabilityZones2 := types.ListNull(types.StringType)
	if len(in.AvailabilityZones) > 0 {
		azElements := []attr.Value{}
		for _, az := range in.AvailabilityZones {
			azElements = append(azElements, types.StringValue(az))
		}
		availabilityZones2, d = types.ListValue(types.StringType, azElements)
		diags = append(diags, d...)
	}
	v.AvailabilityZones = availabilityZones2

	subnets := types.SetNull(types.StringType)
	if len(in.Subnets) > 0 {
		snElements := []attr.Value{}
		for _, sn := range in.Subnets {
			snElements = append(snElements, types.StringValue(sn))
		}
		subnets, d = types.SetValue(types.StringType, snElements)
		diags = append(diags, d...)
	}
	v.Subnets = subnets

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

	if in.IAM != nil {
		// get state iam
		stIams := make([]IamValue, 0, len(state.Iam.Elements()))
		if !state.Iam.IsNull() {
			d = state.Iam.ElementsAs(ctx, &stIams, false)
			diags = append(diags, d...)
		}

		stIam := IamValue{}
		if len(stIams) > 0 {
			stIam = stIams[0]
		}

		iam := NewIamValueNull()
		d = iam.Flatten(ctx, in.IAM, stIam)
		diags = append(diags, d...)
		iamElements := []attr.Value{iam}
		v.Iam, d = types.ListValue(IamValue{}.Type(ctx), iamElements)
		diags = append(diags, d...)
	} else {
		v.Iam = types.ListNull(IamValue{}.Type(ctx))
	}

	if in.SSH != nil {
		ssh := NewSshValueNull()
		d = ssh.Flatten(ctx, in.SSH)
		diags = append(diags, d...)
		v.Ssh, d = types.ListValue(SshValue{}.Type(ctx), []attr.Value{ssh})
		diags = append(diags, d...)
	} else {
		v.Ssh = types.ListNull(SshValue{}.Type(ctx))
	}

	if in.Placement != nil {
		placement := NewPlacementValueNull()
		d = placement.Flatten(ctx, in.Placement)
		diags = append(diags, d...)
		v.Placement, d = types.ListValue(PlacementValue{}.Type(ctx), []attr.Value{placement})
		diags = append(diags, d...)
	} else {
		v.Placement = types.ListNull(PlacementValue{}.Type(ctx))
	}

	if in.InstanceSelector != nil {
		instanceSel := NewInstanceSelectorValueNull()
		d = instanceSel.Flatten(ctx, in.InstanceSelector)
		diags = append(diags, d...)
		v.InstanceSelector, d = types.ListValue(InstanceSelectorValue{}.Type(ctx), []attr.Value{instanceSel})
		diags = append(diags, d...)
	} else {
		v.InstanceSelector = types.ListNull(InstanceSelectorValue{}.Type(ctx))
	}

	if in.Bottlerocket != nil {
		bottlerkt := NewBottleRocketValueNull()
		d = bottlerkt.Flatten(ctx, in.Bottlerocket)
		diags = append(diags, d...)
		v.BottleRocket, d = types.ListValue(BottleRocketValue{}.Type(ctx), []attr.Value{bottlerkt})
		diags = append(diags, d...)
	} else {
		v.BottleRocket = types.ListNull(BottleRocketValue{}.Type(ctx))
	}

	if in.InstancesDistribution != nil {
		instDistribution := NewInstancesDistributionValueNull()
		d = instDistribution.Flatten(ctx, in.InstancesDistribution)
		diags = append(diags, d...)
		v.InstancesDistribution, d = types.ListValue(InstancesDistributionValue{}.Type(ctx), []attr.Value{instDistribution})
		diags = append(diags, d...)
	} else {
		v.InstancesDistribution = types.ListNull(InstancesDistributionValue{}.Type(ctx))
	}

	asgMetricsCollection := types.ListNull(AsgMetricsCollectionValue{}.Type(ctx))
	if len(in.ASGMetricsCollection) > 0 {
		amcList := []attr.Value{}
		for _, val := range in.ASGMetricsCollection {
			amc := NewAsgMetricsCollectionValueNull()
			d = amc.Flatten(ctx, val)
			diags = append(diags, d...)
			amcList = append(amcList, amc)
		}
		asgMetricsCollection, d = types.ListValue(AsgMetricsCollectionValue{}.Type(ctx), amcList)
		diags = append(diags, d...)
	}
	v.AsgMetricsCollection = asgMetricsCollection

	taints := nullOrEmptySetFromState(state.Taints, TaintsValue{}.Type(ctx))
	if len(in.Taints) > 0 {
		stTaints := []TaintsValue{}
		if !state.Taints.IsNull() {
			for _, sT := range state.Taints.Elements() {
				stTaints = append(stTaints, sT.(TaintsValue))
			}
		}

		taintsList := []attr.Value{}
		for _, val := range in.Taints {
			k := val.Key
			e := val.Effect
			var stTaint TaintsValue
			for _, stT := range stTaints {
				if !stT.IsNull() && !stT.Key.IsNull() && !stT.Effect.IsNull() &&
					getStringValue(stT.Key) == k && getStringValue(stT.Effect) == e {
					stTaint = stT
					break
				}
			}

			taint := NewTaintsValueNull()
			d = taint.Flatten(ctx, val, stTaint)
			diags = append(diags, d...)
			taintsList = append(taintsList, taint)
		}
		taints, d = types.SetValue(TaintsValue{}.Type(ctx), taintsList)
		diags = append(diags, d...)
	}
	v.Taints = taints

	if in.UpdateConfig != nil {
		updateConfig := NewUpdateConfigValueNull()
		d = updateConfig.Flatten(ctx, in.UpdateConfig)
		diags = append(diags, d...)
		v.UpdateConfig, d = types.ListValue(UpdateConfigValue{}.Type(ctx), []attr.Value{updateConfig})
		diags = append(diags, d...)
	} else {
		v.UpdateConfig = types.ListNull(UpdateConfigValue{}.Type(ctx))
	}

	if in.KubeletExtraConfig != nil {
		kubeletExtraConfig := NewKubeletExtraConfigValueNull()
		d = kubeletExtraConfig.Flatten(ctx, in.KubeletExtraConfig)
		diags = append(diags, d...)
		v.KubeletExtraConfig, d = types.ListValue(KubeletExtraConfigValue{}.Type(ctx), []attr.Value{kubeletExtraConfig})
		diags = append(diags, d...)
	} else {
		v.KubeletExtraConfig = types.ListNull(KubeletExtraConfigValue{}.Type(ctx))
	}

	if in.SecurityGroups != nil {
		secGroup := NewSecurityGroupsValueNull()
		d = secGroup.Flatten(ctx, in.SecurityGroups)
		diags = append(diags, d...)
		v.SecurityGroups, d = types.ListValue(SecurityGroupsValue{}.Type(ctx), []attr.Value{secGroup})
		diags = append(diags, d...)
	} else {
		v.SecurityGroups = types.ListNull(SecurityGroupsValue{}.Type(ctx))
	}

	v.state = attr.ValueStateKnown
	return diags
}

func (v *KubeletExtraConfigValue) Flatten(ctx context.Context, in *rafay.KubeletExtraConfig) diag.Diagnostics {
	var diags, d diag.Diagnostics
	if in == nil {
		return diags
	}

	kubeReserved := types.MapNull(types.StringType)
	if len(in.KubeReserved) > 0 {
		kr := map[string]attr.Value{}
		for key, val := range in.KubeReserved {
			kr[key] = types.StringValue(val)
		}
		kubeReserved, d = types.MapValue(types.StringType, kr)
		diags = append(diags, d...)
	}
	v.KubeReserved = kubeReserved

	if in.KubeReservedCGroup != "" {
		v.KubeReservedCgroup = types.StringValue(in.KubeReservedCGroup)
	}

	sysReserved := types.MapNull(types.StringType)
	if len(in.SystemReserved) > 0 {
		sr := map[string]attr.Value{}
		for key, val := range in.SystemReserved {
			sr[key] = types.StringValue(val)
		}
		sysReserved, d = types.MapValue(types.StringType, sr)
		diags = append(diags, d...)
	}
	v.SystemReserved = sysReserved

	evictionHard := types.MapNull(types.StringType)
	if len(in.EvictionHard) > 0 {
		eh := map[string]attr.Value{}
		for key, val := range in.EvictionHard {
			eh[key] = types.StringValue(val)
		}
		evictionHard, d = types.MapValue(types.StringType, eh)
		diags = append(diags, d...)
	}
	v.EvictionHard = evictionHard

	featureGates := types.MapNull(types.BoolType)
	if len(in.FeatureGates) > 0 {
		fg := map[string]attr.Value{}
		for key, val := range in.FeatureGates {
			fg[key] = types.BoolValue(val)
		}
		featureGates, d = types.MapValue(types.BoolType, fg)
		diags = append(diags, d...)
	}
	v.FeatureGates = featureGates

	v.state = attr.ValueStateKnown
	return diags
}

func (v *UpdateConfigValue) Flatten(ctx context.Context, in *rafay.NodeGroupUpdateConfig) diag.Diagnostics {
	var diags diag.Diagnostics
	if in == nil {
		return diags
	}

	if in.MaxUnavailable != nil {
		v.MaxUnavaliable = types.Int64Value(int64(*in.MaxUnavailable))
	}
	if in.MaxUnavailablePercentage != nil {
		v.MaxUnavaliablePercetage = types.Int64Value(int64(*in.MaxUnavailablePercentage))
	}

	v.state = attr.ValueStateKnown
	return diags
}

func (v *TaintsValue) Flatten(ctx context.Context, in rafay.NodeGroupTaint, state TaintsValue) diag.Diagnostics {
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

func (v *AsgMetricsCollectionValue) Flatten(ctx context.Context, in rafay.MetricsCollection) diag.Diagnostics {
	var diags, d diag.Diagnostics

	if in.Granularity != "" {
		v.Granularity = types.StringValue(in.Granularity)
	}

	metrics := types.ListNull(types.StringType)
	if len(in.Metrics) > 0 {
		metricsList := []attr.Value{}
		for _, metric := range in.Metrics {
			metricsList = append(metricsList, types.StringValue(metric))
		}
		metrics, d = types.ListValue(types.StringType, metricsList)
		diags = append(diags, d...)
	}
	v.Metrics = metrics

	v.state = attr.ValueStateKnown
	return diags
}

func (v *InstancesDistributionValue) Flatten(ctx context.Context, in *rafay.NodeGroupInstancesDistribution) diag.Diagnostics {
	var diags, d diag.Diagnostics
	if in == nil {
		return diags
	}

	instanceTypes := types.ListNull(types.StringType)
	if len(in.InstanceTypes) > 0 {
		instanceTypesList := []attr.Value{}
		for _, it := range in.InstanceTypes {
			instanceTypesList = append(instanceTypesList, types.StringValue(it))
		}
		instanceTypes, d = types.ListValue(types.StringType, instanceTypesList)
		diags = append(diags, d...)
	}
	v.InstanceTypes = instanceTypes

	if in.MaxPrice != nil {
		v.MaxPrice = types.Float64PointerValue(in.MaxPrice)
	}
	if in.OnDemandBaseCapacity != nil {
		v.OnDemandBaseCapacity = types.Int64Value(int64(*in.OnDemandBaseCapacity))
	}

	if in.OnDemandPercentageAboveBaseCapacity != nil {
		v.OnDemandPercentageAboveBaseCapacity = types.Int64Value(int64(*in.OnDemandPercentageAboveBaseCapacity))
	}
	if in.SpotInstancePools != nil {
		v.SpotInstancePools = types.Int64Value(int64(*in.SpotInstancePools))
	}
	if in.SpotAllocationStrategy != "" {
		v.SpotAllocationStrategy = types.StringValue(in.SpotAllocationStrategy)
	}
	if in.CapacityRebalance != nil {
		v.CapacityRebalance = types.BoolPointerValue(in.CapacityRebalance)
	} else {
		v.CapacityRebalance = types.BoolValue(false)
	}

	v.state = attr.ValueStateKnown
	return diags
}

func (v *BottleRocketValue) Flatten(ctx context.Context, in *rafay.NodeGroupBottlerocket) diag.Diagnostics {
	var diags diag.Diagnostics
	if in == nil {
		return diags
	}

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

func (v *InstanceSelectorValue) Flatten(ctx context.Context, in *rafay.InstanceSelector) diag.Diagnostics {
	var diags diag.Diagnostics

	if in == nil {
		return diags
	}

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

func (v *PlacementValue) Flatten(ctx context.Context, in *rafay.Placement) diag.Diagnostics {
	var diags diag.Diagnostics

	if in == nil {
		return diags
	}

	if in.GroupName != "" {
		v.Group = types.StringValue(in.GroupName)
	}

	v.state = attr.ValueStateKnown
	return diags
}

func (v *SshValue) Flatten(ctx context.Context, in *rafay.NodeGroupSSH) diag.Diagnostics {
	var diags, d diag.Diagnostics
	if in == nil {
		return diags
	}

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

func (v *SecurityGroupsValue) Flatten(ctx context.Context, in *rafay.NodeGroupSGs) diag.Diagnostics {
	var diags, d diag.Diagnostics
	if in == nil {
		return diags
	}

	if in.WithShared != nil {
		v.WithShared = types.BoolPointerValue(in.WithShared)
	} else {
		v.WithShared = types.BoolValue(true)
	}
	if in.WithLocal != nil {
		v.WithLocal = types.BoolPointerValue(in.WithLocal)
	} else {
		v.WithLocal = types.BoolValue(true)
	}

	attachIds := types.ListNull(types.StringType)
	if len(in.AttachIDs) > 0 {
		aidsElements := []attr.Value{}
		for _, aid := range in.AttachIDs {
			aidsElements = append(aidsElements, types.StringValue(aid))
		}
		attachIds, d = types.ListValue(types.StringType, aidsElements)
		diags = append(diags, d...)
	}
	v.AttachIds = attachIds

	v.state = attr.ValueStateKnown
	return diags
}

func (v *IamValue) Flatten(ctx context.Context, in *rafay.NodeGroupIAM, state IamValue) diag.Diagnostics {
	var diags, d diag.Diagnostics
	if in == nil {
		return diags
	}

	var isPolicyV1, isPolicyV2 bool
	if !state.IsNull() && !state.AttachPolicyV2.IsNull() && !state.AttachPolicyV2.IsUnknown() &&
		getStringValue(state.AttachPolicyV2) != "" {
		isPolicyV2 = true
	}
	if !state.IsNull() && !state.AttachPolicy.IsNull() && !state.AttachPolicy.IsUnknown() {
		isPolicyV1 = true
	}

	if in.AttachPolicy != nil {
		if isPolicyV1 && !isPolicyV2 {
			attachPolicy := NewAttachPolicyValueNull()
			d = attachPolicy.Flatten(ctx, in.AttachPolicy)
			diags = append(diags, d...)
			v.AttachPolicy, d = types.SetValue(AttachPolicyValue{}.Type(ctx), []attr.Value{attachPolicy})
			diags = append(diags, d...)

			v.AttachPolicyV2 = types.StringNull()
		} else {
			var json2 = jsoniter.ConfigCompatibleWithStandardLibrary
			jsonBytes, err := json2.Marshal(in.AttachPolicy)
			if err != nil {
				diags.AddError("Attach Policy Marshal Error", err.Error())
			}
			v.AttachPolicyV2 = types.StringValue(string(jsonBytes))

			v.AttachPolicy = types.SetNull(AttachPolicyValue{}.Type(ctx))
		}
	} else {
		v.AttachPolicy = types.SetNull(AttachPolicyValue{}.Type(ctx))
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
		addonPolicies := NewIamNodeGroupWithAddonPoliciesValueNull()
		d = addonPolicies.Flatten(ctx, in.WithAddonPolicies)
		diags = append(diags, d...)
		addonPoliciesElements := []attr.Value{addonPolicies}
		v.IamNodeGroupWithAddonPolicies, d = types.ListValue(IamNodeGroupWithAddonPoliciesValue{}.Type(ctx), addonPoliciesElements)
		diags = append(diags, d...)
	} else {
		v.IamNodeGroupWithAddonPolicies = types.ListNull(IamNodeGroupWithAddonPoliciesValue{}.Type(ctx))
	}

	v.state = attr.ValueStateKnown
	return diags
}

func (v *AttachPolicyValue) Flatten(ctx context.Context, in *rafay.InlineDocument) diag.Diagnostics {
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

	statement := types.SetNull(StatementValue{}.Type(ctx))
	if len(in.Statement) > 0 {
		stms := []attr.Value{}
		for _, stm := range in.Statement {
			sv := NewStatementValueNull()
			d = sv.Flatten(ctx, stm)
			diags = append(diags, d...)
			stms = append(stms, sv)
		}
		statement, d = types.SetValue(StatementValue{}.Type(ctx), stms)
		diags = append(diags, d...)
	}
	v.Statement = statement

	v.state = attr.ValueStateKnown
	return diags
}

func (v *StatementValue) Flatten(ctx context.Context, in rafay.InlineStatement) diag.Diagnostics {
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

func (v *IamNodeGroupWithAddonPoliciesValue) Flatten(ctx context.Context, in *rafay.NodeGroupIAMAddonPolicies) diag.Diagnostics {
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
