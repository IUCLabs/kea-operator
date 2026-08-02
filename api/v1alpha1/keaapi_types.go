package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// KeaAPISpec defines the REST API service that manages KeaSubnet and
// KeaClientClass CRs (a Terraform-friendly alternative to GitOps-managed CRs).
type KeaAPISpec struct {
	// Replicas of the API server.
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=1
	// +optional
	Replicas *int32 `json:"replicas,omitempty"`

	// Image is the kea-api container image.
	// +optional
	Image string `json:"image,omitempty"`

	// TokenSecretName is a Secret holding the bearer token under key "token".
	// If the Secret does not exist the operator creates one with a random
	// token (so it may instead be pre-seeded, e.g. by a Vault static secret).
	// +optional
	TokenSecretName string `json:"tokenSecretName,omitempty"`

	// Service configures how the API is exposed.
	// +optional
	Service KeaAPIServiceSpec `json:"service,omitempty"`

	// Resources for the API container.
	// +optional
	Resources corev1.ResourceRequirements `json:"resources,omitempty"`

	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`
	// +optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`
	// +optional
	Affinity *corev1.Affinity `json:"affinity,omitempty"`
}

// KeaAPIServiceSpec configures the API Service.
type KeaAPIServiceSpec struct {
	// +kubebuilder:default=ClusterIP
	// +optional
	Type corev1.ServiceType `json:"type,omitempty"`
	// +kubebuilder:default=8080
	// +optional
	Port int32 `json:"port,omitempty"`
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
}

// KeaAPIStatus captures observed state.
type KeaAPIStatus struct {
	// +optional
	Phase string `json:"phase,omitempty"`
	// Endpoint is the in-cluster base URL of the API.
	// +optional
	Endpoint string `json:"endpoint,omitempty"`
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=kapi
// +kubebuilder:printcolumn:name="Endpoint",type=string,JSONPath=`.status.endpoint`
// +kubebuilder:printcolumn:name="Ready",type=integer,JSONPath=`.status.readyReplicas`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`

// KeaAPI spawns the REST API service Deployment.
type KeaAPI struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KeaAPISpec   `json:"spec,omitempty"`
	Status KeaAPIStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// KeaAPIList contains a list of KeaAPI.
type KeaAPIList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []KeaAPI `json:"items"`
}

func init() {
	SchemeBuilder.Register(&KeaAPI{}, &KeaAPIList{})
}
