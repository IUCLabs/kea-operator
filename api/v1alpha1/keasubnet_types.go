package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// OptionData is a rendered DHCPv4 option value (subnet- or class-scoped).
type OptionData struct {
	// Name of the option, e.g. "routers", "domain-name-servers".
	// +optional
	Name string `json:"name,omitempty"`
	// Code of the option (alternative to Name).
	// +optional
	Code int `json:"code,omitempty"`
	// Data is the option value(s), comma-separated per Kea convention.
	Data string `json:"data"`
	// Space defaults to "dhcp4".
	// +optional
	Space string `json:"space,omitempty"`
	// CSVFormat controls whether Data is parsed as CSV (default true in Kea).
	// +optional
	CSVFormat *bool `json:"csvFormat,omitempty"`
}

// KeaSubnetSpec defines a single DHCPv4 subnet served by a KeaCluster.
type KeaSubnetSpec struct {
	// ClusterRef selects the owning KeaCluster by name. Empty means every
	// KeaCluster in the namespace.
	// +optional
	ClusterRef string `json:"clusterRef,omitempty"`

	// Subnet is the CIDR, e.g. "10.0.13.0/24".
	Subnet string `json:"subnet"`

	// ID is the stable Kea subnet id. When zero the operator assigns one
	// deterministically from the sorted set of subnets.
	// +optional
	ID int `json:"id,omitempty"`

	// Pools are dynamic ranges, e.g. "10.0.13.200 - 10.0.13.220". A subnet
	// with no pool is still declared so relayed requests on that network are
	// serviced (matching, option delivery) without dynamic allocation.
	// +optional
	Pools []string `json:"pools,omitempty"`

	// Routers is the default-gateway list (routers option).
	// +optional
	Routers []string `json:"routers,omitempty"`

	// DNSServers is the domain-name-servers option.
	// +optional
	DNSServers []string `json:"dnsServers,omitempty"`

	// DomainName is the per-subnet domain-name option.
	// +optional
	DomainName string `json:"domainName,omitempty"`

	// NextServer is the TFTP server address for PXE (siaddr / next-server).
	// +optional
	NextServer string `json:"nextServer,omitempty"`

	// BootFileName sets the PXE boot file for this subnet (overridden by class).
	// +optional
	BootFileName string `json:"bootFileName,omitempty"`

	// ClientClasses restricts the subnet to the listed client classes.
	// +optional
	ClientClasses []string `json:"clientClasses,omitempty"`

	// ValidLifetime overrides the cluster default lease time for this subnet.
	// +optional
	ValidLifetime int `json:"validLifetime,omitempty"`

	// OptionData carries any additional option values for the subnet.
	// +optional
	OptionData []OptionData `json:"optionData,omitempty"`
}

// KeaSubnetStatus captures observed state.
type KeaSubnetStatus struct {
	// +optional
	Phase string `json:"phase,omitempty"`
	// AssignedID is the subnet id that was rendered into kea config.
	// +optional
	AssignedID int `json:"assignedID,omitempty"`
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=ksn
// +kubebuilder:printcolumn:name="Cluster",type=string,JSONPath=`.spec.clusterRef`
// +kubebuilder:printcolumn:name="Subnet",type=string,JSONPath=`.spec.subnet`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`

// KeaSubnet is one DHCPv4 subnet declaration referenced to a KeaCluster.
type KeaSubnet struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KeaSubnetSpec   `json:"spec,omitempty"`
	Status KeaSubnetStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// KeaSubnetList contains a list of KeaSubnet.
type KeaSubnetList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []KeaSubnet `json:"items"`
}

func init() {
	SchemeBuilder.Register(&KeaSubnet{}, &KeaSubnetList{})
}
