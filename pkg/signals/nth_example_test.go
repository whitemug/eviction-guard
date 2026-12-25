/*
Copyright 2026 Whitemug.

Licensed under the MIT License.
See LICENSE in the project root for license information.
*/

package signals_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilyaml "k8s.io/apimachinery/pkg/util/yaml"

	egv1a1 "github.com/whitemug/eviction-guard/api/v1alpha1"
	"github.com/whitemug/eviction-guard/pkg/signals"
)

// TestEKSNodeTerminationHandlerExample guards the AWS NTH example policy and
// its catalog entry. The YAML must decode into a policy whose customSignals
// match the taint keys AWS Node Termination Handler writes (when taintNode is
// enabled), and docs/signals.md must document every key used by the example.
func TestEKSNodeTerminationHandlerExample(t *testing.T) {
	root := filepath.Join("..", "..")
	raw, err := os.ReadFile(filepath.Join(root, "examples", "policy-eks-nth.yaml"))
	if err != nil {
		t.Fatalf("read example policy: %v", err)
	}

	var policy egv1a1.EvictionGuardPolicy
	if err := utilyaml.UnmarshalStrict(raw, &policy); err != nil {
		t.Fatalf("decode example policy: %v", err)
	}
	if policy.APIVersion != egv1a1.GroupVersion.String() || policy.Kind != "EvictionGuardPolicy" {
		t.Fatalf("unexpected type %q %q", policy.APIVersion, policy.Kind)
	}
	if policy.Name == "" || policy.SpareReplicasOrDefault() < 1 || len(policy.Spec.Backends) == 0 {
		t.Fatalf("example policy is incomplete: %+v", policy.Spec)
	}

	wantKeys := []string{
		"aws-node-termination-handler/spot-itn",
		"aws-node-termination-handler/scheduled-maintenance",
		"aws-node-termination-handler/asg-lifecycle-termination",
		"aws-node-termination-handler/rebalance-recommendation",
	}

	doc, err := os.ReadFile(filepath.Join(root, "docs", "signals.md"))
	if err != nil {
		t.Fatalf("read signal catalog: %v", err)
	}
	catalog := string(doc)

	clean := &corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "nth-node"}}
	if signals.Vulnerable(clean, &policy) {
		t.Fatal("clean node must not match the NTH example policy")
	}

	for _, key := range wantKeys {
		if !strings.Contains(catalog, key) {
			t.Errorf("docs/signals.md does not document NTH taint key %q", key)
		}

		// NTH sets the event ID as the taint value and applies --taint-effect
		// (default NoSchedule), so the recipe must match on the key alone.
		tainted := clean.DeepCopy()
		tainted.Spec.Taints = []corev1.Taint{{Key: key, Value: "event-123", Effect: corev1.TaintEffectNoSchedule}}
		if !signals.Vulnerable(tainted, &policy) {
			t.Errorf("example policy should match NTH taint %q", key)
		}
	}

	// Cordon-only NTH nodes stay covered by the default NodeCordoned signal.
	cordoned := clean.DeepCopy()
	cordoned.Spec.Unschedulable = true
	if !signals.Vulnerable(cordoned, &policy) {
		t.Fatal("cordoned node should match the built-in NodeCordoned signal")
	}

	// Unrelated taints must not trigger the policy.
	other := clean.DeepCopy()
	other.Spec.Taints = []corev1.Taint{{Key: "example.com/unrelated", Effect: corev1.TaintEffectNoSchedule}}
	if signals.Vulnerable(other, &policy) {
		t.Fatal("unrelated taint must not match the NTH example policy")
	}
}
