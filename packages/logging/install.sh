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
envsubst '${IDO_FLUENT_LOG_PATH}, ${IDO_FLUENT_ALERT_LOG_LEVEL}, ${IDO_DOCKER_CONTAINER_MIRROR}, ${IDO_LOGGING_MONITORING}' < "${base}/values-fluent-bit-override.yaml" > "${base}/values-fluent-bit.yaml"
"${base}/../check-undefined-env.sh" "${base}/values-fluent-bit.yaml"
helm upgrade fluent-bit --install --create-namespace --namespace logging --timeout 30m ${ssa_args} -f "${base}"/values-fluent-bit.yaml "${base}"/fluent-bit

# Install fluent-bit-to-alertmanager
if [ "$IDO_FLUENT_ALERT_LOG_LEVEL" != "none" ]; then
  envsubst < "${base}/values-fluent-bit-to-alertmanager-override.yaml" > "${base}"/values-fluent-bit-to-alertmanager.yaml
  "${base}/../check-undefined-env.sh" "${base}/values-fluent-bit-to-alertmanager.yaml"
  helm upgrade fluent-bit-to-alertmanager --install --create-namespace --namespace logging --timeout 30m ${ssa_args} -f "${base}"/values-fluent-bit-to-alertmanager.yaml "${base}"/fluent-bit-to-alertmanager
fi
