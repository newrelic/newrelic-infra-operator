// Copyright 2022 New Relic Corporation. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package agent_test

import (
	"testing"

	"github.com/go-logr/logr/testr"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/newrelic/newrelic-infra-operator/internal/mutator/pod/agent"
	"github.com/newrelic/newrelic-infra-operator/internal/testutil"
	"github.com/newrelic/newrelic-infra-operator/internal/webhook"
)

func findProjectedTokenVolume(p *corev1.Pod) *corev1.Volume {
	for i := range p.Spec.Volumes {
		if p.Spec.Volumes[i].Name == agent.ProjectedTokenVolumeName {
			return &p.Spec.Volumes[i]
		}
	}

	return nil
}

func mountsToken(c corev1.Container) bool {
	for _, m := range c.VolumeMounts {
		if m.Name == agent.ProjectedTokenVolumeName || m.MountPath == agent.ServiceAccountMountPath {
			return true
		}
	}

	return false
}

func mutateProjectedToken(t *testing.T, enabled bool, p *corev1.Pod) *corev1.Pod {
	t.Helper()

	c := fake.NewClientBuilder().WithObjects(getCRB(testResourcePrefix)).Build()
	config := getConfig()
	config.AgentConfig.ProjectedToken = agent.ProjectedToken{Enabled: enabled, Audience: "aud"}

	i, err := config.New(c, c, testr.New(t))
	if err != nil {
		t.Fatalf("creating injector: %v", err)
	}

	if err := i.Mutate(testutil.ContextWithDeadline(t), p, webhook.RequestOptions{Namespace: testNamespace}); err != nil {
		t.Fatalf("mutating Pod: %v", err)
	}

	return p
}

func requireTokenProjection(t *testing.T, p *corev1.Pod) {
	t.Helper()

	v := findProjectedTokenVolume(p)
	if v == nil || v.Projected == nil || len(v.Projected.Sources) != 3 {
		t.Fatalf("expected projected volume with 3 sources, got %+v", v)
	}

	tok := v.Projected.Sources[0].ServiceAccountToken
	if tok == nil || *tok.ExpirationSeconds != 3600 || tok.Audience != "aud" {
		t.Fatalf("unexpected token projection: %+v", tok)
	}
}

func requireOnlySidecarMountsToken(t *testing.T, p *corev1.Pod) {
	t.Helper()

	if mountsToken(p.Spec.Containers[0]) {
		t.Fatalf("application container must not mount the token")
	}

	sidecar := p.Spec.Containers[1]
	if sidecar.Name != agent.AgentSidecarName || !mountsToken(sidecar) {
		t.Fatalf("sidecar must mount the token, got %+v", sidecar.VolumeMounts)
	}
}

func Test_Mutate_projected_token_when_automount_is_disabled_on_the_pod_and_feature_enabled(t *testing.T) {
	t.Parallel()

	p := getEmptyPod()
	p.Spec.AutomountServiceAccountToken = ptr.To(false)
	p = mutateProjectedToken(t, true, p)

	requireTokenProjection(t, p)
	requireOnlySidecarMountsToken(t, p)

	if p.Spec.AutomountServiceAccountToken == nil || *p.Spec.AutomountServiceAccountToken {
		t.Fatalf("automountServiceAccountToken must stay false")
	}
}

func Test_Mutate_projected_token_when_service_account_disabled_automount_so_pod_has_no_token_volume(t *testing.T) {
	t.Parallel()

	p := mutateProjectedToken(t, true, getEmptyPod())

	if findProjectedTokenVolume(p) == nil {
		t.Fatalf("expected projected volume")
	}
}

func Test_Mutate_projected_token_does_nothing_when_pod_already_has_token_volume(t *testing.T) {
	t.Parallel()

	p := getEmptyPod()
	p.Spec.Volumes = []corev1.Volume{{
		Name: "kube-api-access-abcde",
		VolumeSource: corev1.VolumeSource{Projected: &corev1.ProjectedVolumeSource{
			Sources: []corev1.VolumeProjection{{ServiceAccountToken: &corev1.ServiceAccountTokenProjection{Path: "token"}}},
		}},
	}}
	p = mutateProjectedToken(t, true, p)

	if findProjectedTokenVolume(p) != nil {
		t.Fatalf("projected volume must not be added")
	}
}

func Test_Mutate_projected_token_does_nothing_when_feature_disabled(t *testing.T) {
	t.Parallel()

	p := getEmptyPod()
	p.Spec.AutomountServiceAccountToken = ptr.To(false)
	p = mutateProjectedToken(t, false, p)

	if findProjectedTokenVolume(p) != nil || mountsToken(p.Spec.Containers[1]) {
		t.Fatalf("feature disabled must not change behavior")
	}
}

func Test_Mutate_projected_token_rejects_expiration_below_kubelet_minimum(t *testing.T) {
	t.Parallel()

	config := getConfig()
	config.AgentConfig.ProjectedToken = agent.ProjectedToken{Enabled: true, ExpirationSeconds: 60}

	c := fake.NewClientBuilder().Build()
	if _, err := config.New(c, c, testr.New(t)); err == nil {
		t.Fatalf("expected validation error")
	}
}
