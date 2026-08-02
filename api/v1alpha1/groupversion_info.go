// Package v1alpha1 contains the kea.unkin.net API types.
package v1alpha1

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/scheme"
)

var (
	// GroupVersion is the group/version used to register these objects.
	GroupVersion = schema.GroupVersion{Group: "kea.unkin.net", Version: "v1alpha1"}

	// SchemeBuilder registers the kea.unkin.net types with a scheme.
	SchemeBuilder = &scheme.Builder{GroupVersion: GroupVersion}

	// AddToScheme adds the kea.unkin.net types to a scheme.
	AddToScheme = SchemeBuilder.AddToScheme
)
