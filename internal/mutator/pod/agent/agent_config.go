// Copyright 2022 New Relic Corporation. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package agent

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
)

// InfraAgentConfig holds the user's configuration for the sidecar to be injected.
type InfraAgentConfig struct {
	// Here we can map the whole user configuration from helm chart.
	ConfigSelectors    []ConfigSelector   `json:"configSelectors"`
	Image              Image              `json:"image"`
	PodSecurityContext PodSecurityContext `json:"podSecurityContext"`
	CustomAttributes   CustomAttributes   `json:"customAttributes"`
	ProjectedToken     ProjectedToken     `json:"projectedToken"`
}

// ProjectedToken configures the injection of an explicit, short-lived ServiceAccount token that is mounted only
// into the injected sidecar. It is used for Pods which have automountServiceAccountToken disabled, either in the
// Pod spec or in the ServiceAccount, so the application containers still do not receive any API credentials.
type ProjectedToken struct {
	// Enabled turns on the injection. Disabled by default so existing behavior does not change.
	Enabled bool `json:"enabled"`
	// ExpirationSeconds is the requested token lifetime. Kubelet enforces a minimum of 600 and refreshes the
	// file on disk before it expires.
	ExpirationSeconds int64 `json:"expirationSeconds"`
	// Audience of the token. Empty means the API server default audience.
	Audience string `json:"audience"`
}

// Image config.
type Image struct {
	Repository string            `json:"repository"`
	Tag        string            `json:"tag"`
	PullPolicy corev1.PullPolicy `json:"pullPolicy"`
}

// PodSecurityContext config.
type PodSecurityContext struct {
	RunAsUser  int64 `json:"runAsUser"`
	RunAsGroup int64 `json:"runAsGroup"`
}

// ConfigSelector allows you to set resourceRequirements and extraEnvVars based on labels.
type ConfigSelector struct {
	ResourceRequirements *corev1.ResourceRequirements `json:"resourceRequirements"`
	ExtraEnvVars         map[string]string            `json:"extraEnvVars"`
	LabelSelector        metav1.LabelSelector         `json:"labelSelector"`

	selector labels.Selector `json:"-"`
	hash     string          `json:"-"`
}
