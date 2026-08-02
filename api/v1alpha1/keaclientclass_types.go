package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// KeaClientClassSpec defines a PXE boot client-class, typically matching the
// DHCP client architecture option (code 93).
type KeaClientClassSpec struct {
	// ClusterRef selects the owning KeaCluster by name. Empty means every
	// KeaCluster in the namespace.
	// +optional
	ClusterRef string `json:"clusterRef,omitempty"`

	// Test is a raw Kea class-match expression. When empty it is generated
	// from ArchHex.
	// +optional
	Test string `json:"test,omitempty"`

	// ArchHex is a convenience list of client-architecture values (option 93),
	// e.g. ["0x0000"] or ["0x0007","0x0009"]. Rendered into a Test expression
	// of the form: option[93].hex == 0x0007 or option[93].hex == 0x0009.
	// +optional
	ArchHex []string `json:"archHex,omitempty"`

	// BootFileName handed to matching clients (option 67 / boot-file-name).
	// +optional
	BootFileName string `json:"bootFileName,omitempty"`

	// NextServer overrides siaddr for matching clients.
	// +optional
	NextServer string `json:"nextServer,omitempty"`

	// ServerHostname (sname) for matching clients.
	// +optional
	ServerHostname string `json:"serverHostname,omitempty"`

	// OptionData carries additional options set for matching clients.
	// +optional
	OptionData []OptionData `json:"optionData,omitempty"`
}

// KeaClientClassStatus captures observed state.
type KeaClientClassStatus struct {
	// +optional
	Phase string `json:"phase,omitempty"`
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=kcc
// +kubebuilder:printcolumn:name="Cluster",type=string,JSONPath=`.spec.clusterRef`
// +kubebuilder:printcolumn:name="BootFile",type=string,JSONPath=`.spec.bootFileName`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`

// KeaClientClass is a PXE boot class matched on the client architecture.
type KeaClientClass struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KeaClientClassSpec   `json:"spec,omitempty"`
	Status KeaClientClassStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// KeaClientClassList contains a list of KeaClientClass.
type KeaClientClassList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []KeaClientClass `json:"items"`
}

func init() {
	SchemeBuilder.Register(&KeaClientClass{}, &KeaClientClassList{})
}
