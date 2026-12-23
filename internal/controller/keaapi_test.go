package controller

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	v1alpha1 "github.com/IUCLabs/kea-operator/api/v1alpha1"
)

func newAPIFixture() *v1alpha1.KeaAPI {
	return &v1alpha1.KeaAPI{
		ObjectMeta: metav1.ObjectMeta{Name: "kea-api", Namespace: "dhcp-system"},
		Spec: v1alpha1.KeaAPISpec{
			Service: v1alpha1.KeaAPIServiceSpec{Port: 9090},
		},
	}
}

func reconcileAPI(t *testing.T, objs ...client.Object) client.Client {
	t.Helper()
	scheme := testScheme(t)
	cl := fake.NewClientBuilder().
		WithScheme(scheme).
		WithStatusSubresource(&v1alpha1.KeaAPI{}).
		WithObjects(objs...).
		Build()
	r := &KeaAPIReconciler{Client: cl, Scheme: scheme}
	if _, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "dhcp-system", Name: "kea-api"}}); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	return cl
}

func apiContainer(t *testing.T, cl client.Client) corev1.Container {
	t.Helper()
	var dep appsv1.Deployment
	if err := cl.Get(context.Background(), types.NamespacedName{Namespace: "dhcp-system", Name: "kea-api"}, &dep); err != nil {
		t.Fatalf("deployment not found: %v", err)
	}
	if n := len(dep.Spec.Template.Spec.Containers); n != 1 {
		t.Fatalf("want 1 container, got %d", n)
	}
	return dep.Spec.Template.Spec.Containers[0]
}

func assertImageEntrypointContainer(t *testing.T, c corev1.Container) {
	t.Helper()
	if c.Command != nil {
		t.Errorf("container must use the image entrypoint, got command %v", c.Command)
	}
	if c.Args != nil {
		t.Errorf("unexpected args %v", c.Args)
	}
	if c.Image != defaultAPIImage {
		t.Errorf("image = %q, want %q", c.Image, defaultAPIImage)
	}
	if len(c.Ports) != 1 || c.Ports[0].Name != "http" || c.Ports[0].ContainerPort != 9090 {
		t.Errorf("ports = %+v, want http:9090", c.Ports)
	}
	env := map[string]corev1.EnvVar{}
	for _, e := range c.Env {
		env[e.Name] = e
	}
	if env["LISTEN_ADDR"].Value != ":9090" {
		t.Errorf("LISTEN_ADDR = %q, want :9090", env["LISTEN_ADDR"].Value)
	}
	if env["TARGET_NAMESPACE"].Value != "dhcp-system" {
		t.Errorf("TARGET_NAMESPACE = %q, want dhcp-system", env["TARGET_NAMESPACE"].Value)
	}
	tok := env["KEA_API_TOKEN"].ValueFrom
	if tok == nil || tok.SecretKeyRef == nil || tok.SecretKeyRef.Name != "kea-api-token" || tok.SecretKeyRef.Key != "token" {
		t.Errorf("KEA_API_TOKEN must reference secret kea-api-token/token, got %+v", tok)
	}
}

// TestKeaAPIUsesImageEntrypoint guards against overriding the container
// command: the ko-built image runs /ko-app/api via its entrypoint and has no
// kea-api binary on $PATH.
func TestKeaAPIUsesImageEntrypoint(t *testing.T) {
	cl := reconcileAPI(t, newAPIFixture())
	assertImageEntrypointContainer(t, apiContainer(t, cl))
}

// TestKeaAPIClearsStaleCommand checks that a Deployment rendered by an older
// operator with Command ["kea-api"] has the override removed on reconcile.
func TestKeaAPIClearsStaleCommand(t *testing.T) {
	stale := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "kea-api", Namespace: "dhcp-system"},
		Spec: appsv1.DeploymentSpec{
			Selector: &metav1.LabelSelector{MatchLabels: apiLabels("kea-api")},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: apiLabels("kea-api")},
				Spec: corev1.PodSpec{Containers: []corev1.Container{{
					Name:    "kea-api",
					Image:   defaultAPIImage,
					Command: []string{"kea-api"},
				}}},
			},
		},
	}
	cl := reconcileAPI(t, newAPIFixture(), stale)
	assertImageEntrypointContainer(t, apiContainer(t, cl))
}
