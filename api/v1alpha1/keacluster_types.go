package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// HAMode selects the Kea High Availability hook operating mode.
// +kubebuilder:validation:Enum=hot-standby;load-balancing
type HAMode string

const (
	// HAHotStandby runs one active (primary) server; the standby only serves
	// when the primary is detected down. Preferred for PXE-only, low-volume,
	// ephemeral leases where split-pool double allocation must be avoided.
	HAHotStandby HAMode = "hot-standby"
	// HALoadBalancing splits clients across both peers by a hash.
	HALoadBalancing HAMode = "load-balancing"
)

// HASpec configures the libdhcp_ha hook shared between the cluster replicas.
type HASpec struct {
	// Mode is the HA operating mode.
	// +kubebuilder:default=hot-standby
	// +optional
	Mode HAMode `json:"mode,omitempty"`

	// HeartbeatDelay is the interval (ms) between HA heartbeats.
	// +kubebuilder:default=10000
	// +kubebuilder:validation:Minimum=1000
	// +optional
	HeartbeatDelay int `json:"heartbeatDelay,omitempty"`

	// MaxResponseDelay (ms) before a peer is considered unresponsive.
	// +kubebuilder:default=60000
	// +kubebuilder:validation:Minimum=1000
	// +optional
	MaxResponseDelay int `json:"maxResponseDelay,omitempty"`

	// MaxAckDelay (ms) a client may wait before HA considers it unacked.
	// +kubebuilder:default=5000
	// +kubebuilder:validation:Minimum=0
	// +optional
	MaxAckDelay int `json:"maxAckDelay,omitempty"`

	// MaxUnackedClients before a partner is declared to be in a failure state.
	// +kubebuilder:default=5
	// +kubebuilder:validation:Minimum=0
	// +optional
	MaxUnackedClients int `json:"maxUnackedClients,omitempty"`
}

// OptionDef is a custom DHCPv4 option definition (e.g. the PXE client
// architecture option, code 93).
type OptionDef struct {
	Name string `json:"name"`
	Code int    `json:"code"`
	// Type is a Kea option data type, e.g. "uint16", "string", "ipv4-address".
	Type string `json:"type"`
	// Space defaults to "dhcp4".
	// +kubebuilder:default=dhcp4
	// +optional
	Space string `json:"space,omitempty"`
	// Array marks the option as an array of Type.
	// +optional
	Array bool `json:"array,omitempty"`
	// RecordTypes is a comma-separated list for record-type options.
	// +optional
	RecordTypes string `json:"recordTypes,omitempty"`
	// Encapsulate names an option space this option encapsulates.
	// +optional
	Encapsulate string `json:"encapsulate,omitempty"`
}

// ClusterServiceSpec configures the anycast LoadBalancer Service that fronts
// the DHCP replicas. DHCP traffic arrives unicast via router relays to the
// anycast address (typically a PureLB-assigned IP), so no host networking is
// required.
type ClusterServiceSpec struct {
	// Type of the DHCP Service. Defaults to LoadBalancer for anycast exposure.
	// +kubebuilder:default=LoadBalancer
	// +optional
	Type corev1.ServiceType `json:"type,omitempty"`

	// LoadBalancerIP requests a specific (anycast) address.
	// +optional
	LoadBalancerIP string `json:"loadBalancerIP,omitempty"`

	// LoadBalancerClass selects the LB implementation (e.g. purelb.io/purelb).
	// +optional
	LoadBalancerClass *string `json:"loadBalancerClass,omitempty"`

	// IPAddressPool is a convenience for the PureLB service-group annotation.
	// +optional
	IPAddressPool string `json:"ipAddressPool,omitempty"`

	// Annotations are merged onto the Service (e.g. PureLB pool selection).
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
}

// KeaClusterSpec defines the desired state of a KeaCluster.
type KeaClusterSpec struct {
	// Replicas is the number of kea-dhcp4 servers. HA is designed around 2.
	// +kubebuilder:default=2
	// +kubebuilder:validation:Minimum=1
	// +optional
	Replicas *int32 `json:"replicas,omitempty"`

	// Image is the kea-dhcp4 + kea-ctrl-agent container image.
	// +optional
	Image string `json:"image,omitempty"`

	// DomainName is the global domain-name option handed to clients.
	// +optional
	DomainName string `json:"domainName,omitempty"`

	// DefaultLeaseTime in seconds (valid-lifetime).
	// +kubebuilder:default=1200
	// +kubebuilder:validation:Minimum=1
	// +optional
	DefaultLeaseTime int `json:"defaultLeaseTime,omitempty"`

	// MaxLeaseTime in seconds (max-valid-lifetime).
	// +kubebuilder:default=86400
	// +kubebuilder:validation:Minimum=1
	// +optional
	MaxLeaseTime int `json:"maxLeaseTime,omitempty"`

	// NTPServers are handed to clients as the ntp-servers option.
	// +optional
	NTPServers []string `json:"ntpServers,omitempty"`

	// OptionDefs are custom option definitions (e.g. PXE client-arch, code 93).
	// +optional
	OptionDefs []OptionDef `json:"optionDefs,omitempty"`

	// HA configures the libdhcp_ha hook between replicas.
	// +optional
	HA HASpec `json:"ha,omitempty"`

	// Service configures the anycast LoadBalancer fronting the replicas.
	// +optional
	Service ClusterServiceSpec `json:"service,omitempty"`

	// Resources for the kea containers.
	// +optional
	Resources corev1.ResourceRequirements `json:"resources,omitempty"`

	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`
	// +optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`
	// +optional
	Affinity *corev1.Affinity `json:"affinity,omitempty"`
}

// KeaClusterStatus captures the observed state of a KeaCluster.
type KeaClusterStatus struct {
	// +optional
	Phase string `json:"phase,omitempty"`
	// +optional
	Replicas int32 `json:"replicas,omitempty"`
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`
	// ActivePeer is the pod currently acting as the HA primary.
	// +optional
	ActivePeer string `json:"activePeer,omitempty"`
	// ServiceIP is the anycast address assigned to the DHCP Service.
	// +optional
	ServiceIP string `json:"serviceIP,omitempty"`
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=kc
// +kubebuilder:printcolumn:name="Mode",type=string,JSONPath=`.spec.ha.mode`
// +kubebuilder:printcolumn:name="Ready",type=integer,JSONPath=`.status.readyReplicas`
// +kubebuilder:printcolumn:name="ServiceIP",type=string,JSONPath=`.status.serviceIP`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`

// KeaCluster spawns a StatefulSet of kea-dhcp4 servers with an HA control
// channel and an anycast DHCP Service.
type KeaCluster struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KeaClusterSpec   `json:"spec,omitempty"`
	Status KeaClusterStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// KeaClusterList contains a list of KeaCluster.
type KeaClusterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []KeaCluster `json:"items"`
}

func init() {
	SchemeBuilder.Register(&KeaCluster{}, &KeaClusterList{})
}
