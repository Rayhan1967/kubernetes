terraform {
  required_version = ">= 1.0"

  required_providers {
    null = {
      source  = "hashicorp/null"
      version = ">= 3.0"
    }
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = ">= 2.0"
    }
  }
}

provider "kubernetes" {
  config_path = "~/.kube/config"
}

locals {
  kubeconfig_path = pathexpand("~/.kube/kind-config-${var.cluster_name}")
  cluster_config = <<-EOT
    kind: Cluster
    apiVersion: kind.x-k8s.io/v1alpha4
    name: ${var.cluster_name}
    nodes:
    - role: control-plane
      kubeadmConfigPatches:
      - |
        kind: InitConfiguration
        nodeRegistration:
          kubeletExtraArgs:
            node-labels: "ingress-ready=true"
      extraPortMappings:
      - containerPort: 80
        hostPort: 80
        protocol: TCP
      - containerPort: 443
        hostPort: 443
        protocol: TCP
      - containerPort: 3000
        hostPort: 3000
        protocol: TCP
      - containerPort: 9090
        hostPort: 9090
        protocol: TCP
    - role: worker
    - role: worker
  EOT
}

resource "null_resource" "kind_cluster" {
  triggers = {
    cluster_name  = var.cluster_name
    kubernetes_version = var.kubernetes_version
  }

  provisioner "local-exec" {
    command = <<EOT
      set -e

      echo "Creating Kind cluster configuration..."
      mkdir -p ~/.kube
      cat > /tmp/kind-config-${var.cluster_name}.yaml <<EOF
${local.cluster_config}
EOF

      echo "Checking if Kind cluster exists..."
      if kind get clusters 2>/dev/null | grep -q "^${var.cluster_name}$"; then
        echo "Cluster ${var.cluster_name} already exists, deleting..."
        kind delete cluster --name ${var.cluster_name}
      fi

      echo "Creating Kind cluster..."
      kind create cluster --name ${var.cluster_name} \
        --config /tmp/kind-config-${var.cluster_name}.yaml \
        --wait ${var.wait_timeout}

      echo "Cluster created successfully!"
      kind get kubeconfig --name ${var.cluster_name} > ${local.kubeconfig_path}
      echo "Kubeconfig saved to ${local.kubeconfig_path}"
    EOT
  }
}

resource "null_resource" "install_ingress" {
  triggers = {
    cluster_name = var.cluster_name
  }

  provisioner "local-exec" {
    command = <<EOT
      echo "Installing Nginx Ingress Controller..."
      kubectl apply -f https://raw.githubusercontent.com/kubernetes/ingress-nginx/main/deploy/static/provider/kind/deploy.yaml

      echo "Waiting for ingress-nginx controller..."
      kubectl wait --namespace ingress-nginx \
        --for=condition=ready pod \
        --selector=app.kubernetes.io/component=controller \
        --timeout=120s || true
    EOT
  }

  depends_on = [null_resource.kind_cluster]
}

resource "null_resource" "install_metrics_server" {
  triggers = {
    cluster_name = var.cluster_name
  }

  provisioner "local-exec" {
    command = <<EOT
      echo "Installing Metrics Server..."
      kubectl apply -f https://raw.githubusercontent.com/kubernetes-sigs/metrics-server/master/manifests.yaml

      echo "Patching Metrics Server for Kind..."
      kubectl patch deployment metrics-server -n kube-system \
        --type=json -p='[{"op":"add","path":"/spec/template/spec/containers/0/args/-","value":"--kubelet-insecure-tls"}]'
    EOT
  }

  depends_on = [null_resource.kind_cluster]
}

resource "null_resource" "install_prometheus_operator" {
  triggers = {
    cluster_name = var.cluster_name
  }

  provisioner "local-exec" {
    command = <<EOT
      echo "Installing Prometheus Operator..."
      kubectl apply -f https://raw.githubusercontent.com/prometheus-operator/prometheus-operator/main/bundle.yaml

      echo "Waiting for Prometheus Operator to be ready..."
      kubectl wait --for=condition=ready pod -l app.kubernetes.io/name=prometheus-operator -n default --timeout=120s || true
    EOT
  }

  depends_on = [null_resource.kind_cluster]
}

resource "null_resource" "deploy_sample_app" {
  triggers = {
    cluster_name = var.cluster_name
  }

  provisioner "local-exec" {
    command = <<EOT
      echo "Deploying sample application..."

      kubectl create namespace devops --dry-run=client -o yaml | kubectl apply -f -

      kubectl apply -f - <<EOF
apiVersion: v1
kind: ConfigMap
metadata:
  name: app-config
  namespace: devops
data:
  LOG_LEVEL: "info"
  ENVIRONMENT: "production"
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: devops-app
  namespace: devops
spec:
  replicas: 2
  selector:
    matchLabels:
      app: devops-app
  template:
    metadata:
      labels:
        app: devops-app
    spec:
      containers:
      - name: app
        image: nginx:alpine
        ports:
        - containerPort: 80
        env:
        - name: PORT
          value: "80"
        livenessProbe:
          httpGet:
            path: /
            port: 80
          initialDelaySeconds: 10
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /
            port: 80
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: devops-app
  namespace: devops
spec:
  type: ClusterIP
  ports:
  - port: 80
    targetPort: 80
  selector:
    app: devops-app
EOF

      echo "Waiting for application to be ready..."
      kubectl wait --for=condition=ready pod -l app=devops-app -n devops --timeout=120s || true
    EOT
  }

  depends_on = [null_resource.kind_cluster]
}

resource "null_resource" "deploy_monitoring" {
  triggers = {
    cluster_name = var.cluster_name
  }

  provisioner "local-exec" {
    command = <<EOT
      echo "Deploying monitoring stack (Prometheus + Grafana)..."

      helm repo add prometheus-community https://prometheus-community.github.io/helm-charts 2>/dev/null || true
      helm repo update

      helm upgrade --install monitoring prometheus-community/kube-prometheus-stack \
        --namespace monitoring \
        --create-namespace \
        --set prometheus.prometheusSpec.retention=7d \
        --set prometheus.prometheusSpec.serviceMonitorSelectorNil=false \
        --set grafana.enabled=true \
        --set grafana.adminPassword=admin123 \
        --set grafana.persistence.enabled=false \
        --set alertmanager.enabled=true \
        --set alertmanager.persistence.enabled=false \
        --set prometheusOperator.admissionWebhooks.enabled=false \
        --wait --timeout 300s

      echo "Creating ServiceMonitor for sample app..."
      kubectl apply -f - <<EOF
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: devops-app-monitor
  namespace: monitoring
  labels:
    release: monitoring
spec:
  selector:
    matchLabels:
      app: devops-app
  endpoints:
  - port: 80
    interval: 30s
  namespaceSelector:
    matchNames:
    - devops
EOF

      echo "Monitoring stack deployed!"
    EOT
  }

  depends_on = [null_resource.kind_cluster, null_resource.install_prometheus_operator]
}

output "kubeconfig_path" {
  description = "Path to cluster kubeconfig"
  value       = local.kubeconfig_path
}

output "cluster_name" {
  description = "Name of the Kind cluster"
  value       = var.cluster_name
}

output "cluster_endpoint" {
  description = "Kubernetes API server endpoint"
  value       = "https://localhost:6443"
}

output "ingress_url" {
  description = "Ingress URL for applications"
  value       = "http://localhost"
}

output "grafana_url" {
  description = "Grafana URL"
  value       = "http://localhost:3000"
}

output "prometheus_url" {
  description = "Prometheus URL"
  value       = "http://localhost:9090"
}