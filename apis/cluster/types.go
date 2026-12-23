/*
Copyright AppsCode Inc. and Contributors

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package cluster

type BasicInfo struct {
	Name           string `json:"name"`
	DisplayName    string `json:"displayName"`
	OwnerID        int64  `json:"ownerID,omitempty"`
	ManagerID      int64  `json:"managerID,omitempty"`
	UserID         int64  `json:"userID,omitempty"`
	ClusterUID     string `json:"clusterUID,omitempty"`
	HubClusterID   string `json:"hubClusterID,omitempty"`
	InfraNamespace string `json:"infraNamespace,omitempty"`
}

// +kubebuilder:validation:Enum=IRSA;PodIdentity
type EksAuthMode string

const (
	EksAuthModeIRSA        EksAuthMode = "IRSA"
	EksAuthModePodIdentity EksAuthMode = "PodIdentity"
)

type ProviderOptions struct {
	Name          string      `json:"name"`
	Credential    string      `json:"credential,omitempty"`
	EksAuthMode   EksAuthMode `json:"eksAuthMode,omitempty"`
	ClusterID     string      `json:"clusterID,omitempty"`
	Project       string      `json:"project,omitempty"`
	Region        string      `json:"region,omitempty"`
	ResourceGroup string      `json:"resourceGroup,omitempty"`
	KubeConfig    string      `json:"kubeConfig,omitempty"`
}

type ComponentOptions struct {
	FluxCD                bool          `json:"fluxCD,omitempty"`
	ArgoCD                ArgoCDOptions `json:"argoCD,omitempty"`
	FeatureSets           []FeatureSet  `json:"featureSets,omitempty"`
	AllFeatures           bool          `json:"allFeatures,omitempty"`
	ClusterProfile        string        `json:"clusterProfile,omitempty"`
	MonitoringClusterName string        `json:"monitoringClusterName,omitempty"`
	SpokeComponents       bool          `json:"spokeComponent,omitempty"`
}

// ArgoCDOptions picks the cluster's Argo CD GitOps strategy: standalone,
// central (PrincipalClusterName), existing (ManagedArgo), or self-as-principal (InClusterArgo.DeployPrincipal).
type ArgoCDOptions struct {
	Enabled              bool           `json:"enabled,omitempty"`
	PrincipalClusterName string         `json:"principalClusterName,omitempty"`
	ManagedArgo          *ManagedArgo   `json:"managedArgo,omitempty"`
	InClusterArgo        *InClusterArgo `json:"inClusterArgo,omitempty"`
}

type ManagedArgo struct {
	ExistingKubeconfig string `json:"existingKubeconfig,omitempty"`
	// Name this cluster is registered as inside the existing Argo CD
	ArgoCDClusterName string `json:"argoCDClusterName,omitempty"`
	Namespace         string `json:"namespace,omitempty"`
}

type InClusterArgo struct {
	DeployPrincipal      bool   `json:"deployPrincipal,omitempty"`
	PrincipalServiceType string `json:"principalServiceType,omitempty"`
}

type FeatureSet struct {
	Name     string   `json:"name"`
	Features []string `json:"features,omitempty"`
}

type ListOptions struct {
	Provider string `json:"provider,omitempty"`
}

type GetOptions struct {
	Name string `json:"name,omitempty"`
}

type CheckOptions struct {
	BasicInfo BasicInfo       `json:"basicInfo,omitempty"`
	Provider  ProviderOptions `json:"provider"`
}

type ImportOptions struct {
	BasicInfo  BasicInfo        `json:"basicInfo,omitempty"`
	Provider   ProviderOptions  `json:"provider,omitempty"`
	Components ComponentOptions `json:"components,omitempty"`
	// OfflineLicense is a raw PEM encoded license for the cluster being imported.
	// Offline installers can't reach the licensor, so the license is supplied by the user.
	OfflineLicense string `json:"offlineLicense,omitempty"`
	// ConfigSyncerLicense is a raw PEM encoded config-syncer license for the cluster being imported.
	// It is optional; OfflineLicense does not cover config-syncer.
	ConfigSyncerLicense string `json:"configSyncerLicense,omitempty"`
}

type ConnectOptions struct {
	Name       string `json:"name"`
	Credential string `json:"credential,omitempty"`
	KubeConfig string `json:"kubeConfig,omitempty"`
}

type ReconfigureOptions struct {
	BasicInfo  BasicInfo        `json:"basicInfo"`
	Components ComponentOptions `json:"components,omitempty"`
	// OfflineLicense is a raw PEM encoded license for the cluster being reconfigured.
	// Offline installers can't reach the licensor, so the license is supplied by the user.
	OfflineLicense string `json:"offlineLicense,omitempty"`
	// ConfigSyncerLicense is a raw PEM encoded config-syncer license for the cluster being reconfigured.
	// It is optional; OfflineLicense does not cover config-syncer.
	ConfigSyncerLicense string `json:"configSyncerLicense,omitempty"`
}

type RemovalOptions struct {
	Name       string           `json:"name"`
	Components ComponentOptions `json:"components,omitempty"`
}
