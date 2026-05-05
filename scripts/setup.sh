#!/bin/bash

set -e

echo "=== DevOps Presentation Setup ==="
echo ""

check_command() {
    if ! command -v $1 &> /dev/null; then
        echo "Error: $1 is not installed"
        exit 1
    fi
}

echo "Checking prerequisites..."
check_command docker
check_command kind
check_command kubectl

echo "Creating Kind cluster..."
kind get clusters | grep -q devops-cluster && echo "Cluster already exists" || kind create cluster --name devops-cluster

echo "Setting up kubectl context..."
kubectl cluster-info --context kind-devops-cluster

echo "Creating namespace..."
kubectl apply -f ../kubernetes/namespace.yaml

echo "Deploying monitoring stack (Prometheus + Grafana)..."
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts 2>/dev/null || true
helm repo update

helm upgrade --install prometheus prometheus-community/kube-prometheus-stack \
  --namespace monitoring \
  --create-namespace \
  --set prometheus.prometheusSpec.retention=12h \
  --set prometheus.prometheusSpec.serviceMonitorSelectorNil=false \
  --set grafana.enabled=true \
  --set grafana.adminPassword=admin123 \
  --set alertmanager.enabled=true \
  --wait --timeout 300s

echo "Deploying application..."
sed 's/\${{ github.sha }}/latest/g' ../kubernetes/deployment.yaml | kubectl apply -f -
sed 's/\${{ github.repository }}/devops\/devops-app/g' ../kubernetes/deployment.yaml | kubectl apply -f - || true

kubectl apply -f ../kubernetes/service.yaml

echo "Waiting for application to be ready..."
kubectl wait --for=condition=available deployment/devops-app -n devops --timeout=120s

echo ""
echo "=== Setup Complete ==="
echo ""
echo "Application:"
echo "  - App: http://localhost:8080 (port-forward required)"
echo "  - Health: http://localhost:8080/health"
echo "  - Metrics: http://localhost:8080/metrics"
echo ""
echo "Monitoring:"
echo "  - kubectl port-forward -n monitoring svc/prometheus-kube-prometheus 9090:9090 &"
echo "  - kubectl port-forward -n monitoring svc/prometheus-grafana 3000:3000 &"
echo ""
echo "Grafana: http://localhost:3000 (admin/admin123)"
echo "Prometheus: http://localhost:9090"
echo ""
echo "To port-forward, run:"
echo "  kubectl port-forward -n monitoring svc/prometheus-grafana 3000:3000"
echo "  kubectl port-forward -n devops svc/devops-app 8080:80"