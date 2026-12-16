#! /bin/bash
set -euao pipefail

base=$(dirname "$0")

echo "##########################################################################"
echo "### Install Logging ###"

# Helm 4 refuses to overwrite fields owned by another manager (a manual edit
# or an older client-side "helm" entry). Take ownership so the upgrade can
# reconcile the object. Helm 3 lacks these flags, so add them only when the
# CLI supports both.
ssa_args=""
helm_upgrade_help=$(helm upgrade --help 2>&1 || true)
if [[ "$helm_upgrade_help" == *--server-side* && "$helm_upgrade_help" == *--force-conflicts* ]]; then
  ssa_args="--server-side=true --force-conflicts"
fi
unset helm_upgrade_help

# Install victoria-logs
envsubst < "${base}/values-vls-override.yaml" > "${base}/values-vls.yaml"
"${base}/../check-undefined-env.sh" "${base}/values-vls.yaml"
helm upgrade victoria-logs --install --create-namespace --namespace logging --wait --timeout 30m ${ssa_args} -f "${base}"/values-vls.yaml "${base}"/victoria-logs-single

# Install fluent-bit
envsubst '${IDO_FLUENT_LOG_PATH}, ${IDO_DOCKER_CONTAINER_MIRROR}, ${IDO_LOGGING_MONITORING}' < "${base}/values-fluent-bit-override.yaml" > "${base}/values-fluent-bit.yaml"
"${base}/../check-undefined-env.sh" "${base}/values-fluent-bit.yaml"
helm upgrade fluent-bit --install --create-namespace --namespace logging --timeout 30m ${ssa_args} -f "${base}"/values-fluent-bit.yaml "${base}"/fluent-bit

# Remove the legacy log-to-Alertmanager bridge.
if helm -n logging status fluent-bit-to-alertmanager >/dev/null 2>&1; then
  helm -n logging uninstall fluent-bit-to-alertmanager \
    || echo "Warning: could not uninstall legacy fluent-bit-to-alertmanager"
fi

# Install vmalert for log-based alerts (selected envsubst keeps $labels/$value
# templates in the rule annotations intact).
if [ "$IDO_LOGGING_ALERT_LOG_LEVEL" != "none" ]; then
  envsubst '${IDO_DOCKER_CONTAINER_MIRROR}, ${IDO_LOGGING_ALERT_LOG_LEVEL}, ${IDO_LOGGING_MONITORING}' < "${base}/values-vmalert-override.yaml" > "${base}/values-vmalert.yaml"
  "${base}/../check-undefined-env.sh" "${base}/values-vmalert.yaml"
  helm upgrade vmalert --install --create-namespace --namespace logging --timeout 30m ${ssa_args} -f "${base}"/values-vmalert.yaml "${base}"/victoria-metrics-alert
else
  if helm -n logging status vmalert >/dev/null 2>&1; then
    helm -n logging uninstall vmalert \
      || echo "Warning: could not uninstall vmalert"
  fi
fi
