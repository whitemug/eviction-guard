# Helm values and manager flags

Use this reference with [Install](install.md). Defaults below match the
[chart values](../charts/eviction-guard/values.yaml) in this checkout. For a
released chart, check the values for the version you install.

## Helm values

Use dotted names with `--set` or nest them in a values file. The chart renders
the manager [Deployment](../charts/eviction-guard/templates/deployment.yaml)
and, optionally, a [default policy](configure.md).

| Value | Default | Purpose |
|---|---|---|
| `image.repository` | `ghcr.io/whitemug/eviction-guard` | Manager image repository. |
| `image.tag` | `"0.2.3"` | Image version, independent of the Helm release name. |
| `image.pullPolicy` | `IfNotPresent` | When to pull the image. |
| `imagePullSecrets` | `[]` | Registry credential references for the pod. |
| `nameOverride` | `""` | Replace the chart name used by the naming helpers. |
| `fullnameOverride` | `""` | Override the generated resource name. |
| `replicaCount` | `2` | Manager pods. Standbys also serve the webhook. |
| `leaderElect` | `true` | Elect a single reconciler across replicas. |
| `resources.requests.cpu`, `resources.requests.memory` | `50m`, `64Mi` | CPU and memory requested per manager. |
| `resources.limits.cpu`, `resources.limits.memory` | `500m`, `256Mi` | CPU and memory limits per manager. |
| `podDisruptionBudget.minAvailable` | `1` | Minimum available manager pods. The chart renders a budget only for more than one replica. |
| `nodeSelector`, `tolerations`, `affinity` | `{}`, `[]`, `{}` | Scheduling constraints for manager pods, not the policy's node filter. |
| `priorityClassName` | `""` | Optional pod priority class. |
| `hostNetwork` | `false` | Whether the manager uses the host network. |
| `podSecurityContext.runAsNonRoot`, `podSecurityContext.runAsUser` | `true`, `65532` | Require a non-root identity and set the pod user ID. |
| `podSecurityContext.runAsGroup`, `podSecurityContext.fsGroup` | `65532`, `65532` | Pod and volume group IDs. |
| `podSecurityContext.seccompProfile.type` | `RuntimeDefault` | Pod seccomp profile. |
| `securityContext.allowPrivilegeEscalation` | `false` | Privilege escalation setting for the manager container. |
| `securityContext.readOnlyRootFilesystem`, `securityContext.runAsNonRoot` | `true`, `true` | Container filesystem and non-root settings. |
| `securityContext.capabilities.drop` | `[ALL]` | Linux capabilities dropped by the container. |
| `serviceAccount.create` | `true` | Create the manager ServiceAccount. |
| `serviceAccount.name` | `""` | Use the generated name when creating, otherwise fall back to `default`. |
| `serviceAccount.annotations` | `{}` | Annotations on the chart-created account. |
| `serviceAccount.automountServiceAccountToken` | `true` | Automount the service account token in the pod. |
| `metrics.bindAddress`, `metrics.port` | `:8080`, `8080` | Metrics listener and pod port. Keep the port numbers aligned. |
| `metrics.service.enabled` | `true` | Render the metrics Service. |
| `healthProbe.bindAddress`, `healthProbe.port` | `:8081`, `8081` | Health listener and pod port used for probes. |
| `networkPolicy.enabled` | `true` | Render the chart's NetworkPolicy. |
| `webhook.enabled` | `true` | Serve the validating webhook, including eviction gating. |
| `webhook.evictionFailurePolicy` | `Fail` | Webhook outage rejects eviction requests cluster-wide, not just for protected workloads. |
| `webhook.deploymentFailurePolicy` | `Ignore` | Admission behavior if Deployment annotation validation is unavailable. |
| `webhook.policyFailurePolicy` | `Fail` | Admission behavior if policy validation is unavailable. |
| `webhook.failurePolicy` | `""` | Deprecated shared setting. Prefer the three individual policies. |
| `webhook.timeoutSeconds` | `5` | Admission request timeout in seconds. |
| `webhook.certDurationDays` | `365` | Lifetime of newly generated Helm serving certificates. Upgrades reuse the existing Secret. |
| `webhook.certManager.enabled` | `false` | Use cert-manager resources instead of Helm-generated certificates. Requires cert-manager. |
| `extraClusterRoleRules` | `[]` | Additional rules for custom backends. See [RBAC](install.md#rbac-for-custom-backends). |
| `defaultPolicy.enabled` | `false` | Create the optional EvictionGuardPolicy. The remaining `defaultPolicy` settings apply only when enabled. |
| `defaultPolicy.name` | `default` | Policy resource name. |
| `defaultPolicy.nodeFilter` | `{}` | Select nodes to watch. Set the intended scope before enabling the policy. |
| `defaultPolicy.spareReplicas` | `1` | Extra replicas per window. |
| `defaultPolicy.maxBuffer` | `4` | Cap on extra replicas per scale-up; zero means unlimited. |
| `defaultPolicy.maxConcurrentWindows` | `8` | Cap on non-deferred windows; additional windows are deferred. |
| `defaultPolicy.maxWindow` | `2h` | Force-cool a window after this duration. |
| `defaultPolicy.backends.deployment.apiVersion`, `defaultPolicy.backends.deployment.kind` | `apps/v1`, `Deployment` | Deployment backend. |
| `defaultPolicy.backends.deployment.patches` | Path: `spec.replicas` | Deployment capacity field. |
| `defaultPolicy.backends.hpa.apiVersion`, `defaultPolicy.backends.hpa.kind` | `autoscaling/v1`, `HorizontalPodAutoscaler` | Autoscaler backend. |
| `defaultPolicy.backends.hpa.patches` | Path: `spec.minReplicas` | Autoscaler capacity floor. |
| `defaultPolicy.scaleBackAfter` | `1m` | Cooling duration after scale-back. |
| `defaultPolicy.stamp.enabled` | `false` | Whether to stamp the target with scaling annotations. |
| `defaultPolicy.disruptionSignals`, `defaultPolicy.customSignals` | `[]`, `[]` | Built-in and custom disruption signals. See the [signal catalog](signals.md). |

## Manager flags

These are the application flags registered in [cmd/main.go](../cmd/main.go),
before any chart overrides. Logging options are registered separately by zap.

| Flag | Manager default | How the chart sets it |
|---|---|---|
| `--leader-elect` | `true` | `leaderElect` |
| `--metrics-bind-address` | `:8080` | `metrics.bindAddress` |
| `--health-probe-bind-address` | `:8081` | `healthProbe.bindAddress` |
| `--webhook-enabled` | `true` | `webhook.enabled` |
| `--webhook-cert-dir` | `""` | When enabled, the chart mounts the serving certificates at `/tmp/k8s-webhook-server/serving-certs` and passes that directory. Otherwise the flag is omitted. |

An empty certificate directory does **not** disable the webhook. When
`--webhook-enabled=true`, the manager exits at startup if
`--webhook-cert-dir` is empty.
