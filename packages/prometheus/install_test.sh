#!/usr/bin/env bash
# Regression test for the Helm 4 server-side apply flags in install.sh.
#
# Helm 4 rejects --force-conflicts unless server-side apply is explicitly
# enabled. An existing release created client-side (for example by Helm 3)
# makes the default --server-side=auto resolve to false, so the installer
# must pass --server-side=true together with --force-conflicts.
set -euo pipefail

repo=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

mkdir -p "$work/bin" "$work/packages/prometheus/kube-prometheus-stack"
cp "$repo/install.sh" "$work/packages/prometheus/install.sh"
cp "$repo/../check-undefined-env.sh" "$work/packages/check-undefined-env.sh"
chmod +x "$work/packages/check-undefined-env.sh"
printf 'test: ${IDO_TEST_VALUE}\nnodeSelector: ${IDO_PROMETHEUS_NODE_SELECTOR}\ntolerations: ${IDO_PROMETHEUS_TOLERATIONS}\n' > "$work/packages/prometheus/values-override.yaml"

cat > "$work/bin/kubectl" <<'EOF'
#!/usr/bin/env bash
if [ -n "${FAKE_KUBECTL_LOG:-}" ]; then
  printf '%s\n' "$*" >> "$FAKE_KUBECTL_LOG"
fi
if [[ " $* " == *" -f - "* ]]; then
  cat >/dev/null
fi
exit 0
EOF

cat > "$work/bin/helm" <<'EOF'
#!/usr/bin/env bash
if [ "${1:-}" = "upgrade" ] && [[ " $* " == *" --help "* ]]; then
  cat "$FAKE_HELM_HELP"
  exit 0
fi
if [ "${1:-}" = "upgrade" ]; then
  printf '%s\n' "$*" >> "$FAKE_HELM_LOG"
  exit 0
fi
exit 1
EOF
chmod +x "$work/bin/kubectl" "$work/bin/helm"

# Help text shapes: Helm 4 exposes both flags; Helm 3 exposes neither.
cat > "$work/help-helm4.txt" <<'EOF'
      --force-conflicts    if set server-side apply will force changes against conflicts
      --server-side string must be "true", "false" or "auto" (default "auto")
EOF
cat > "$work/help-helm3.txt" <<'EOF'
      --atomic             if set, upgrade process rolls back changes made in case of failed upgrade
EOF

failures=0

run_install() {
  local help_file=$1
  local log_file=$2
  shift 2
  : > "$log_file"
  env PATH="$work/bin:$PATH" \
    FAKE_HELM_HELP="$help_file" \
    FAKE_HELM_LOG="$log_file" \
    FAKE_KUBECTL_LOG="$log_file.kubectl" \
    IDO_DINGTALK_ENABLED=false \
    IDO_FEISHU_ENABLED=false \
    IDO_WECHAT_ENABLED=false \
    IDO_EMAIL_ENABLED=false \
    IDO_ALERTING_LANG=en \
    IDO_GHCR_CONTAINER_MIRROR=ghcr.io \
    IDO_PROMETHEUS_NODE_SELECTOR='{kubernetes.io/os: linux}' \
    IDO_PROMETHEUS_TOLERATIONS='[]' \
    IDO_PROMETHEUS_NODE= \
    IDO_PROMETHEUS_TAINT_NODE=false \
    IDO_TEST_VALUE=value \
    "$@" \
    bash "$work/packages/prometheus/install.sh" >/dev/null 2>&1
}

# Helm 4: --force-conflicts must be paired with explicit server-side apply.
if run_install "$work/help-helm4.txt" "$work/helm4.log"; then
  line=$(cat "$work/helm4.log")
  if [[ " $line " != *" --server-side=true "* || " $line " != *" --force-conflicts "* ]]; then
    echo "FAIL: Helm 4 invocation missing SSA flags: $line"
    failures=$((failures + 1))
  fi
else
  echo "FAIL: install.sh failed under the Helm 4 stub"
  failures=$((failures + 1))
fi

# Helm 3: neither flag exists, so neither may be passed.
if run_install "$work/help-helm3.txt" "$work/helm3.log"; then
  line=$(cat "$work/helm3.log")
  if [[ " $line " == *" --server-side"* || " $line " == *" --force-conflicts"* ]]; then
    echo "FAIL: Helm 3 invocation received unsupported flags: $line"
    failures=$((failures + 1))
  fi
else
  echo "FAIL: install.sh failed under the Helm 3 stub"
  failures=$((failures + 1))
fi

# Email enabled with SMTP auth: create the email password Secret and remove
# the legacy hard-coded Secret.
if run_install "$work/help-helm4.txt" "$work/email.log" \
    IDO_EMAIL_ENABLED=true \
    IDO_EMAIL_USERNAME=user \
    IDO_EMAIL_PASSWORD=s3cret; then
  if ! grep -q "create secret generic alertmanager-email-password -n monitoring --from-literal=authPassword=s3cret" "$work/email.log.kubectl"; then
    echo "FAIL: email password Secret was not created"
    failures=$((failures + 1))
  fi
  if ! grep -q "delete secret email-password --ignore-not-found" "$work/email.log.kubectl"; then
    echo "FAIL: legacy email-password Secret was not cleaned up"
    failures=$((failures + 1))
  fi
else
  echo "FAIL: install.sh failed with email enabled"
  failures=$((failures + 1))
fi

# Email disabled: delete any existing email password Secret.
if run_install "$work/help-helm4.txt" "$work/email-off.log"; then
  if ! grep -q "delete secret alertmanager-email-password --ignore-not-found" "$work/email-off.log.kubectl"; then
    echo "FAIL: email password Secret was not deleted when email is disabled"
    failures=$((failures + 1))
  fi
else
  echo "FAIL: install.sh failed with email disabled"
  failures=$((failures + 1))
fi

# Node affinity: label the selected node and render the selector/tolerations.
if run_install "$work/help-helm4.txt" "$work/affinity.log" \
    IDO_PROMETHEUS_NODE=devops-2 \
    IDO_PROMETHEUS_NODE_SELECTOR='{kubernetes.io/os: linux, monitoring: "yes"}' \
    IDO_PROMETHEUS_TOLERATIONS='[{key: monitoring, operator: Equal, value: "yes", effect: NoSchedule}]'; then
  if ! grep -q "label node devops-2 monitoring=yes --overwrite" "$work/affinity.log.kubectl"; then
    echo "FAIL: selected node was not labelled for node affinity"
    failures=$((failures + 1))
  fi
  if grep -q "taint node devops-2" "$work/affinity.log.kubectl"; then
    echo "FAIL: node was tainted while the taint checkbox was off"
    failures=$((failures + 1))
  fi
  if ! grep -q 'nodeSelector: {kubernetes.io/os: linux, monitoring: "yes"}' "$work/packages/prometheus/values.yaml"; then
    echo "FAIL: rendered values.yaml does not contain the templated nodeSelector"
    failures=$((failures + 1))
  fi
  if ! grep -q 'tolerations: \[{key: monitoring, operator: Equal, value: "yes", effect: NoSchedule}\]' "$work/packages/prometheus/values.yaml"; then
    echo "FAIL: rendered values.yaml does not contain the templated tolerations"
    failures=$((failures + 1))
  fi
else
  echo "FAIL: install.sh failed with node affinity enabled"
  failures=$((failures + 1))
fi

# Node affinity with the taint checkbox on: taint the selected node too.
if run_install "$work/help-helm4.txt" "$work/taint.log" \
    IDO_PROMETHEUS_NODE=devops-2 \
    IDO_PROMETHEUS_TAINT_NODE=true; then
  if ! grep -q "taint node devops-2 monitoring=yes:NoSchedule --overwrite" "$work/taint.log.kubectl"; then
    echo "FAIL: selected node was not tainted when the taint checkbox was on"
    failures=$((failures + 1))
  fi
else
  echo "FAIL: install.sh failed with node tainting enabled"
  failures=$((failures + 1))
fi

# No node selected: neither label nor taint is applied.
if run_install "$work/help-helm4.txt" "$work/no-affinity.log"; then
  if grep -qE "(label|taint) node " "$work/no-affinity.log.kubectl"; then
    echo "FAIL: node was labelled or tainted without a selected node"
    failures=$((failures + 1))
  fi
else
  echo "FAIL: install.sh failed with node affinity disabled"
  failures=$((failures + 1))
fi

if [ "$failures" -ne 0 ]; then
  exit 1
fi
echo "PASS: Helm 3/4 server-side apply flags, email Secret and node affinity handling"
