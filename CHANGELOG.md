# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## Unreleased

### enhancement
- Add `config.infraAgentInjection.agentConfig.projectedToken` to give the injected sidecar its own projected ServiceAccount token (with the cluster CA and namespace) when the Pod has `automountServiceAccountToken: false`, so the sidecar can reach the Kubernetes API on EKS Fargate without mounting a token in the application container. Disabled by default. Add `automountServiceAccountToken` and `projectedServiceAccountToken` chart values so the operator and the admission webhook Jobs can run with `automountServiceAccountToken: false`. When enabled, a short-lived projected token, the cluster CA and the namespace are mounted only in the operator container and the `create`/`patch` Job containers. [769](https://github.com/newrelic/newrelic-infra-operator/pull/769)

## v1.3.1 - 2026-12-07

### ⛓️ Dependencies
- Updated go module directive to v1.27.4
- Updated k8s.io/utils digest to ca04ba5
- Updated go 0.x dependencies
- Updated alpine to v3.25.0

## v1.3.0 - 2026-11-09

### 🛡️ Security notices
- Update golang.org/x/net to v0.62.0

### ⛓️ Dependencies
- Updated alpine to v3.24.4

## v1.2.3 - 2026-10-27

### 🐞 Bug fixes
- Set `protocol: TCP` on the Service port so Helm 4 server-side apply no longer rejects it on install @TmNguyen12 [#755](https://github.com/newrelic/newrelic-infra-operator/pull/755)

### ⛓️ Dependencies
- Updated go module directive to v1.27.3
- Updated alpine to v3.24.3

## v1.2.2 - 2026-10-26

### dependency
- Update golang.org/x/net to v0.61.0 @dbudziwojski [#747](https://github.com/newrelic/newrelic-infra-operator/pull/747)

### ⛓️ Dependencies
- Updated kubernetes monorepo to v0.37.1
- Updated sigs.k8s.io/controller-runtime to v0.25.2

## v1.2.1 - 2026-10-19

### 🐞 Bug fixes
- Grant `watch` on `nodes`, `pods`, `services` and `namespaces` in the injected infra-agent ClusterRole so the sidecar's informer works on EKS Fargate, matching the permissions the DaemonSet already has @TmNguyen12 [#738](https://github.com/newrelic/newrelic-infra-operator/pull/738)
- Stop setting an empty `caBundle` on the MutatingWebhookConfiguration so `helm upgrade` with Helm 4 server-side apply no longer conflicts with the certgen patch job @TmNguyen12 [#743](https://github.com/newrelic/newrelic-infra-operator/pull/743)

### ⛓️ Dependencies
- Updated go module directive to v1.27.2

## v1.2.0 - 2026-09-21

### 🚀 Enhancements
- Add support for Kubernetes 1.36, remove support for 1.31 [#733](https://github.com/newrelic/newrelic-infra-operator/pull/733)

### ⛓️ Dependencies
- Updated alpine to v3.24.2

## v1.1.2 - 2026-08-31

### dependency
- Updated go to v1.26.6 @dbudziwojski [#725](https://github.com/newrelic/newrelic-infra-operator/pull/725)

## v1.1.2 - 2026-08-24

### ⛓️ Dependencies
- Updated kubernetes monorepo to v0.36.4
- Updated github.com/go-logr/logr to v1.4.4 - [Changelog 🔗](https://github.com/go-logr/logr/releases/tag/v1.4.4)

## v1.1.1 - 2026-07-20

### ⛓️ Dependencies
- Updated go module directive to v1.26.5
- Updated k8s.io/utils digest to cf1189d

## v1.1.0 - 2026-07-13

### 🚀 Enhancements
- Add support for Kubernetes 1.35, remove support for 1.30 @jamescripter [#706](https://github.com/newrelic/newrelic-infra-operator/pull/706)

## v1.0.0 - 2026-07-01

### ⚠️️ Breaking changes ⚠️
- v3 Fargate support. You may need to update your image repo and tag to point to the new sidecar images. @danielstokes [#707](https://github.com/newrelic/newrelic-infra-operator/pull/707)

## v0.27.5 - 2026-06-29

### dependency
- Update golang.org/x/net to v0.56.0 @dbudziwojski [#703](https://github.com/newrelic/newrelic-infra-operator/pull/703)

### ⛓️ Dependencies
- Updated k8s.io/utils digest to a95e086

## v0.27.4 - 2026-06-22

### ⛓️ Dependencies
- Updated alpine to v3.24.1
- Updated k8s.io/utils digest to ff6756f
- Updated kubernetes monorepo to v0.36.2

## v0.27.3 - 2026-06-11

### dependency
- Updating Common library to 2.3.1 @philip-r-beckwith (#691)[[https://github.com/newrelic/newrelic-infra-operator/pull/691](https://github.com/newrelic/newrelic-infra-operator/pull/691)\]

### ⛓️ Dependencies
- Updated kubernetes monorepo to v0.36.1
- Updated alpine to v3.24.0

## v0.27.2 - 2026-04-20

### ⛓️ Dependencies
- Updated alpine to v3.23.4
- Updated go to v1.26.2

## v0.27.1 - 2026-04-13

### ⛓️ Dependencies
- Updated kubernetes monorepo to v0.35.3
- Updated k8s.io/utils digest

## v0.27.0 - 2026-03-23

### 🚀 Enhancements
- Add global.images registry, pullSecrets, and pullPolicy support @dpacheconr [#603](https://github.com/newrelic/newrelic-infra-operator/pull/603)

## v0.26.7 - 2026-03-09

### ⛓️ Dependencies
- Updated kubernetes packages to v0.35.2
- Updated k8s.io/utils digest to b8788ab
- Updated go to v1.26.1
- Updated sigs.k8s.io/controller-runtime to v0.23.3

## v0.26.6 - 2026-03-02

### 🐞 Bug fixes
- Added comprehensive global value inheritance test suite with 35 test cases validating proper propagation and override precedence of global configuration values @dpacheconr (#613)[[https://github.com/newrelic/newrelic-infra-operator/pull/613](https://github.com/newrelic/newrelic-infra-operator/pull/613)\]

## v0.26.5 - 2026-02-02

### ⛓️ Dependencies
- Updated go to v1.25.6
- Updated k8s.io/utils digest
- Updated kubernetes packages to v0.35.0
- Updated alpine to v3.23.3

## v0.26.4 - 2025-12-29

### ⛓️ Dependencies
- Updated k8s.io/utils digest

## v0.26.3 - 2025-12-22

### ⛓️ Dependencies
- Updated go to v1.25.5
- Updated kubernetes packages to v0.34.3
- Updated alpine to v3.23.2

## v0.26.2 - 2025-12-08

### ⛓️ Dependencies
- Updated alpine to v3.23.0

## v0.26.1 - 2025-11-24

### ⛓️ Dependencies
- Updated go to v1.25.4
- Updated sigs.k8s.io/controller-runtime to v0.22.4
- Updated kubernetes packages to v0.34.2

## v0.26.0 - 2025-10-27

### ⛓️ Dependencies
- Updated k8s.io/utils digest to bc988d5
- Upgraded sigs.k8s.io/controller-runtime from 0.21.0 to 0.22.3

## v0.25.1 - 2025-10-20

### ⛓️ Dependencies
- Updated github.com/go-logr/logr to v1.4.3 - [Changelog 🔗](https://github.com/go-logr/logr/releases/tag/v1.4.3)
- Updated go to v1.25.3

## v0.25.0 - 2025-10-13

### 🚀 Enhancements
- Add support for k8s v1.34.0, remove support for v1.29.5 @TmNguyen12 [#590](https://github.com/newrelic/newrelic-infra-operator/pull/590)

### ⛓️ Dependencies
- Updated alpine to v3.22.2
- Updated k8s.io/api, k8s.io/apimachinery, k8s.io/client-go to v0.34.1 @TmNguyen12 [#590](https://github.com/newrelic/newrelic-infra-operator/pull/590)

## v0.24.0 - 2025-09-29

### 🚀 Enhancements
- Update controller-runtime & k8s go client, address breaking changes @ramkrishankumarN @kondracek-nr [#581](https://github.com/newrelic/newrelic-infra-operator/pull/581)

## v0.23.1 - 2025-09-15

### ⛓️ Dependencies
- Update golang.org/x/oauth2 to v0.27.0 @TmNguyen12 [#568](https://github.com/newrelic/newrelic-infra-operator/pull/568)
- Updated go to v1.25.1
- Updated sigs.k8s.io/yaml to v1.6.0

## v0.23.0 - 2025-08-11

### 🚀 Enhancements
- Add support for k8s v1.33.0 remove support for v1.28.0 @TmNguyen12 [#564](https://github.com/newrelic/newrelic-infra-operator/pull/564)

## v0.22.4 - 2025-08-04

### ⛓️ Dependencies
- Updated alpine to v3.22.1

## v0.22.3 - 2025-07-14

### ⛓️ Dependencies
- Updated go to v1.24.5

## v0.22.2 - 2025-06-23

### ⛓️ Dependencies
- Updated go to v1.24.4

## v0.22.1 - 2025-06-02

### ⛓️ Dependencies
- Updated alpine to v3.22.0

## v0.22.0 - 2025-03-24

### 🚀 Enhancements
- Add v1.32 support and drop support for v1.27 @kpattaswamy [#529](https://github.com/newrelic/newrelic-infra-operator/pull/529)

### ⛓️ Dependencies
- Upgraded github.com/google/go-cmp from 0.6.0 to 0.7.0 - [Changelog 🔗](https://github.com/google/go-cmp/releases/tag/v0.7.0)

## v0.21.6 - 2025-02-17

### ⛓️ Dependencies
- Updated alpine to v3.21.3

## v0.21.5 - 2025-01-20

### ⛓️ Dependencies
- Updated go to v1.23.5

## v0.21.4 - 2025-01-13

### ⛓️ Dependencies
- Updated alpine to v3.21.2

## v0.21.3 - 2024-12-23

### ⛓️ Dependencies
- Updated go to v1.23.4
- Updated k8s.io/utils digest

## v0.21.2 - 2024-12-09

### ⛓️ Dependencies
- Updated alpine to v3.21.0

## v0.21.1 - 2024-11-18

### ⛓️ Dependencies
- Updated k8s.io/utils digest
- Updated go to v1.23.3

## v0.21.0 - 2024-11-04

### 🚀 Enhancements
- Update net to 0.23.0 and protobuf to 1.33.0 @ramkrishankumarN [#481](https://github.com/newrelic/newrelic-infra-operator/pull/481)

## v0.20.0 - 2024-10-28

### 🚀 Enhancements
- Add 1.31 support and drop 1.26 @zeitlerc [#476](https://github.com/newrelic/newrelic-infra-operator/pull/476)

## v0.19.4 - 2024-10-07

### ⛓️ Dependencies
- Updated go to v1.23.2

## v0.19.3 - 2024-09-09

### ⛓️ Dependencies
- Updated alpine to v3.20.3

## v0.19.2 - 2024-09-02

### ⛓️ Dependencies
- Updated k8s.io/utils digest to f90d014

## v0.19.1 - 2024-07-29

### ⛓️ Dependencies
- Updated alpine to v3.20.2
- Updated k8s.io/utils digest

## v0.19.0 - 2024-06-24

### 🚀 Enhancements
- Add 1.29 and 1.30 support and drop 1.25 and 1.24 @dbudziwojskiNR [#451](https://github.com/newrelic/newrelic-infra-operator/pull/451)

### ⛓️ Dependencies
- Updated alpine to v3.20.1

## v0.18.1 - 2024-05-27

### ⛓️ Dependencies
- Updated k8s.io/utils digest to fe8a2dd
- Updated alpine to v3.20.0

## v0.18.0 - 2024-02-26

### 🚀 Enhancements
- Add linux node selector @dbudziwojskiNR [#418](https://github.com/newrelic/newrelic-infra-operator/pull/418)

## v0.17.0 - 2024-02-05

### 🚀 Enhancements
- Add Codecov @dbudziwojskiNR [#407](https://github.com/newrelic/newrelic-infra-operator/pull/407)

## v0.16.3 - 2024-01-29

### ⛓️ Dependencies
- Updated alpine to v3.19.1

## v0.16.2 - 2024-01-22

### ⛓️ Dependencies
- Updated go to v1.21.6

## v0.16.1 - 2024-01-08

### ⛓️ Dependencies
- Updated k8s.io/utils digest to e7106e6

## v0.16.0 - 2023-12-09

### 🚀 Enhancements
- Trigger release creation by @juanjjaramillo [#390](https://github.com/newrelic/newrelic-infra-operator/pull/390)

### ⛓️ Dependencies
- Updated alpine to v3.19.0
- Updated go to v1.21.5

## v0.15.0 - 2023-12-06

### 🚀 Enhancements
- Update reusable workflow dependency by @juanjjaramillo in [#383](https://github.com/newrelic/newrelic-infra-operator/pull/383)

## v0.14.0 - 2023-11-20

### 🚀 Enhancements
- Create E2E resources Helm chart by @juanjjaramillo in [#377](https://github.com/newrelic/newrelic-infra-operator/pull/377)
- Create E2E tests by @juanjjaramillo in [#378](https://github.com/newrelic/newrelic-infra-operator/pull/378)
- Create E2E workflow by @juanjjaramillo in [#379](https://github.com/newrelic/newrelic-infra-operator/pull/379)

## v0.13.0 - 2023-11-13

### 🚀 Enhancements
- Replace k8s v1.28.0-rc.1 with k8s 1.28.3 support by @svetlanabrennan in [#372](https://github.com/newrelic/newrelic-infra-operator/pull/372)

## v0.12.0 - 2023-10-30

### 🚀 Enhancements
- Remove 1.23 support by @svetlanabrennan in [#364](https://github.com/newrelic/newrelic-infra-operator/pull/364)
- Add k8s 1.28.0-rc.1 support by @svetlanabrennan in [#366](https://github.com/newrelic/newrelic-infra-operator/pull/366)

### ⛓️ Dependencies
- Updated sigs.k8s.io/yaml to v1.4.0

## v0.11.3 - 2023-10-23

### ⛓️ Dependencies
- Updated github.com/google/go-cmp to v0.6.0 - [Changelog 🔗](https://github.com/google/go-cmp/releases/tag/v0.6.0)
- Updated k8s.io/utils digest

## v0.11.2 - 2023-10-16

### 🐞 Bug fixes
- Address CVE-2023-3978, CVE-2023-44487 and CVE-2023-39325 by juanjjaramillo in [#354](https://github.com/newrelic/newrelic-infra-operator/pull/354)

## v0.11.1 - 2023-10-03

### 🐞 Bug fixes
- Update k8s versions in CI by @xqi-nr in [#323](https://github.com/newrelic/newrelic-infra-operator/pull/323)
- Refactor `changelog` workflow to use reusable workflow by @juanjjaramillo in [#339](https://github.com/newrelic/newrelic-infra-operator/pull/339)
- Enable automatic release by @juanjjaramillo in [#341](https://github.com/newrelic/newrelic-infra-operator/pull/341)

### ⛓️ Dependencies
- Updated alpine to v3.18.4

## [0.10.2]

### What's Changed
* Update CHANGELOG.md by @juanjjaramillo in https://github.com/newrelic/newrelic-infra-operator/pull/292
* Bump versions by @juanjjaramillo in https://github.com/newrelic/newrelic-infra-operator/pull/293
* chore(deps): bump aquasecurity/trivy-action from 0.10.0 to 0.11.0 by @dependabot in https://github.com/newrelic/newrelic-infra-operator/pull/294
* chore(deps): bump github.com/sirupsen/logrus from 1.9.2 to 1.9.3 by @dependabot in https://github.com/newrelic/newrelic-infra-operator/pull/295
* chore(deps): update newrelic/infrastructure-k8s docker tag to v2.13.10 by @renovate in https://github.com/newrelic/newrelic-infra-operator/pull/296
* chore(deps): bump alpine from 3.18.0 to 3.18.2 by @dependabot in https://github.com/newrelic/newrelic-infra-operator/pull/299
* chore(deps): bump k8s.io/apimachinery from 0.27.2 to 0.27.3 by @dependabot in https://github.com/newrelic/newrelic-infra-operator/pull/301
* chore(deps): bump aquasecurity/trivy-action from 0.11.0 to 0.11.2 by @dependabot in https://github.com/newrelic/newrelic-infra-operator/pull/297
* Upgrade Go Version by @xqi-nr in https://github.com/newrelic/newrelic-infra-operator/pull/302

### New Contributors
* @xqi-nr made their first contribution in https://github.com/newrelic/newrelic-infra-operator/pull/302

**Full Changelog**: https://github.com/newrelic/newrelic-infra-operator/compare/v0.10.1...v0.10.2

## [0.10.1]

### What's Changed
* Bump app and chart versions by @juanjjaramillo in https://github.com/newrelic/newrelic-infra-operator/pull/284
* chore(deps): bump newrelic/infrastructure-k8s from 2.13.6-unprivileged to 2.13.7-unprivileged by @dependabot in https://github.com/newrelic/newrelic-infra-operator/pull/285
* Update Helm unit test reference by @juanjjaramillo in https://github.com/newrelic/newrelic-infra-operator/pull/286
* chore(deps): bump github.com/sirupsen/logrus from 1.9.0 to 1.9.2 by @dependabot in https://github.com/newrelic/newrelic-infra-operator/pull/288
* chore(deps): bump k8s.io/apimachinery from 0.27.1 to 0.27.2 by @dependabot in https://github.com/newrelic/newrelic-infra-operator/pull/290
* chore(deps): bump alpine from 3.17.3 to 3.18.0 by @dependabot in https://github.com/newrelic/newrelic-infra-operator/pull/287

**Full Changelog**: https://github.com/newrelic/newrelic-infra-operator/compare/v0.10.0...v0.10.1

## [0.10.0]

### Changed
* Bump chart version by @htroisi in https://github.com/newrelic/newrelic-infra-operator/pull/267
* Update Renovate configs by @htroisi in https://github.com/newrelic/newrelic-infra-operator/pull/268
* chore(deps): update helm release common-library to v1.1.1 by @renovate in https://github.com/newrelic/newrelic-infra-operator/pull/269
* Bump infrastructure-k8s version from 2.13.5 to 2.13.6 by @htroisi in https://github.com/newrelic/newrelic-infra-operator/pull/271
* chore(deps): bump helm/chart-testing-action from 2.3.1 to 2.4.0 by @dependabot in https://github.com/newrelic/newrelic-infra-operator/pull/270
* Bump chart version by @htroisi in https://github.com/newrelic/newrelic-infra-operator/pull/272
* chore(deps): bump alpine from 3.17.2 to 3.17.3 by @dependabot in https://github.com/newrelic/newrelic-infra-operator/pull/274
* chore(deps): bump sigs.k8s.io/controller-runtime from 0.14.5 to 0.14.6 by @dependabot in https://github.com/newrelic/newrelic-infra-operator/pull/275
* Fix helm unittest by @htroisi in https://github.com/newrelic/newrelic-infra-operator/pull/282
* chore(deps): bump aquasecurity/trivy-action from 0.9.2 to 0.10.0 by @dependabot in https://github.com/newrelic/newrelic-infra-operator/pull/280
* chore(deps): bump actions/github-script from 6.4.0 to 6.4.1 by @dependabot in https://github.com/newrelic/newrelic-infra-operator/pull/276
* chore(deps): bump k8s.io/apimachinery from 0.26.3 to 0.27.1 by @dependabot in https://github.com/newrelic/newrelic-infra-operator/pull/279
* chore(deps): update newrelic/infrastructure-k8s docker tag to v2.13.7 by @renovate in https://github.com/newrelic/newrelic-infra-operator/pull/281

## [0.9.0]

### Changed

* Bump dependencies
* Update Kubernetes image registry (#264)

## [0.8.0]

### Changed

* bump go version and dependencies (#229)

## [0.7.0]

### Changed

* Bumped dependencies

## [0.6.0]

### Changed

* Bumped dependencies

## [0.5.0]

### Changed

Adds Kubernetes 1.22 dependencies updates and some cleanups.

## [0.4.0]

### Changed

#### Modified the volumes names in order to avoid collisions

This change was needed in order to be able to instrument nri-kube-events.

## [0.3.0]

### Changed

First release packaged in the `newrelic-infra-operator` chart

#### Configure in which pods the sidecar should be injected

Policies are available in order to configure in which pods the sidecar should be injected.
Each policy is evaluated independently and if at least one policy matches the operator will inject the sidecar.

Policies are composed by `namespaceSelector` checking the labels of the Pod namespace, `podSelector` checking
the labels of the Pod and `namespace` checking the namespace name. Each of those, if specified, are ANDed.

By default, the policies are configured in order to inject the sidecar in each pod belonging to a Fargate profile.

>Moreover, it is possible to add the label `infra-operator.newrelic.com/disable-injection` to Pods to exclude injection
for a single Pod that otherwise would be selected by the policies.

Please make sure to configure policies correctly to avoid injecting sidecar for pods running on EC2 nodes
already monitored by the infrastructure DaemonSet.

#### Configure the sidecar with labelsSelectors

It is also possible to configure `resourceRequirements` and `extraEnvVars` based on the labels of the mutating Pod.

The current configuration increases the resource requirements for sidecar injected on `KSM` instances. Moreover,
injectes disable the `DISABLE_KUBE_STATE_METRICS` environment variable for Pods not running on `KSM` instances
to decrease the load on the API server.

#### Hash computed for each configWithSelectors

Right now, we hash an injected container without environment variables
or resource requirements. This commit improves that and add all other
configuration options to the mix, which make sense, like cluster name,
resource prefix etc.

Also now, each config selector will have it's own hash, with specific
value, so when config selector configuration changes, only affected pods
will need to be re-created.

Alternatively, we could cache entire configuration struct, however, that
would give a lot of false positives, as in any configuration change, all
pods would have to be re-created.

## [0.2.0]

### Changed

* Moving CustomAttributes in the agentConfig

## [0.1.0]

### Added

* Initial release

<!-- [0.1.0]: https://github.com/newrelic/newrelic-infra-operator/releases/tag/v0.1.0
[0.2.0]: https://github.com/newrelic/newrelic-infra-operator/releases/tag/v0.2.0
[0.3.0]: https://github.com/newrelic/newrelic-infra-operator/releases/tag/v0.3.0
[0.4.0]: https://github.com/newrelic/newrelic-infra-operator/releases/tag/v0.4.0
[0.5.0]: https://github.com/newrelic/newrelic-infra-operator/releases/tag/v0.5.0 -->
