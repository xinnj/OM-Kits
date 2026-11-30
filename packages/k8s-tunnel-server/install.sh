#! /bin/bash
set -euao pipefail

base=$(dirname "$0")

echo "##########################################################################"
echo "### Install K8s Tunnel Server ###"

: "${IDO_TLS_KEY:?IDO_TLS_KEY must be set to tls or tls-disabled}"
: "${IDO_TLS_ACME:?IDO_TLS_ACME must be set to true or false}"
: "${IDO_FORCE_SSL_REDIRECT:?IDO_FORCE_SSL_REDIRECT must be set to true or false}"
: "${IDO_GHCR_CONTAINER_MIRROR:?IDO_GHCR_CONTAINER_MIRROR must be set}"

# The chart requires ingress.host. buildTasks leaves this empty when the
# cluster host is an IP, which cannot be used as an Ingress host.
if [ -z "${IDO_INGRESS_HOSTNAME:-}" ]; then
  echo "IDO_INGRESS_HOSTNAME is empty: K8s Tunnel Server requires a DNS cluster hostname."
  exit 1
fi

# The installer exports IDO_TLS_KEY only. The chart treats ingress.tls.enabled
# as a boolean, so derive an unquoted true/false for envsubst.
if [ "$IDO_TLS_KEY" == "tls" ]; then
  export IDO_TLS_ENABLED=true
else
  export IDO_TLS_ENABLED=false
fi

envsubst < "${base}/values-override.yaml" > "${base}/values.yaml"
"${base}/../check-undefined-env.sh" "${base}/values.yaml"

# kube-system always exists on a reachable cluster, so --create-namespace is
# unnecessary. --wait makes a crash-looping or unpullable tunnel fail this
# task instead of reporting success while clients cannot connect.
helm upgrade k8s-tunnel-server --install --namespace kube-system --wait --timeout 10m \
  -f "${base}/values.yaml" "${base}/k8s-tunnel-server-chart"
