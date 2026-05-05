# DevOps Presentation - Monitoring with Grafana + CI/CD

Presentation ini mendemonstrasikan implementasi lengkap DevOps pipeline dengan monitoring menggunakan Grafana dan alerting ke email.

## 📋 Struktur Project

```
devops-presentation/
├── app/                      # Go application
│   ├── main.go              # Application source code
│   ├── go.mod               # Go module dependencies
│   ├── Dockerfile          # Multi-stage Docker build
│   ├── docker-compose.yml  # Local development stack
│   └── prometheus.yml      # Prometheus configuration
├── terraform/               # Infrastructure as Code
│   ├── main.tf             # Kind cluster provisioning
│   ├── variables.tf        # Variables
│   └── outputs.tf          # Outputs
├── kubernetes/              # Kubernetes manifests
│   ├── namespace.yaml      # Namespace definition
│   ├── deployment.yaml    # Application deployment
│   ├── service.yaml       # Service definition
│   └── service-monitor.yaml # Prometheus ServiceMonitor
├── monitoring/             # Monitoring stack
│   ├── docker-compose.yml # Grafana + Prometheus stack
│   ├── prometheus.yml     # Prometheus config
│   ├── alerting-rules.yml # Alert rules
│   ├── alertmanager.yml   # Alert manager config
│   ├── dashboards/        # Grafana dashboards
│   └── datasources/       # Grafana datasources
└── .github/workflows/      # CI/CD pipeline
    └── ci-cd.yml          # GitHub Actions workflow
```

## 🚀 Quick Start

### 1. Clone dan Setup

```bash
git clone <repository-url>
cd devops-presentation
```

### 2. Local Development (Docker Compose)

```bash
cd app
docker-compose up -d
```

Akses:
- Application: http://localhost:8080
- Prometheus: http://localhost:9090
- Grafana: http://localhost:3000 (admin/admin123)
- Node Exporter: http://localhost:9100
- cAdvisor: http://localhost:8081
- Mailhog: http://localhost:8025

### 3. Build dan Run dengan Kind

```bash
# Install Kind
brew install kind

# Create cluster
kind create cluster --name devops-cluster

# Deploy application
kubectl apply -f kubernetes/

# Deploy monitoring
kubectl apply -f monitoring/
```

## 📊 Grafana Setup untuk Email Alert

### Config SMTP untuk Gmail

1. Login ke Grafana: http://localhost:3000
2. Navigate ke: Configuration → Notification channels
3. Create new channel dengan settings:

```
Name: Email Alert
Type: Email
Addresses: your-email@gmail.com
Single email: off

SMTP Server: smtp.gmail.com:587
Skip verify: off
STARTTLS: on

User: your-email@gmail.com
Password: [Gmail App Password]
```

### Gmail App Password Setup

1. Enable 2-Factor Authentication di Google Account
2. Go to: https://myaccount.google.com/apppasswords
3. Create new app password untuk "Mail"
4. Use password tersebut di Grafana SMTP config

### Create Alert di Grafana

1. Navigate ke: Alerting → Alert rules
2. Create new alert rule:
   - Metric: `up{job="devops-app"}`
   - Condition: `IS BELOW 1`
   - For: `1m`
   - Notification channel: Email Alert

## 🔄 CI/CD Pipeline

Pipeline otomatis dengan GitHub Actions:

```
1. Checkout Code
2. Setup Go 1.21
3. Run Tests (go test)
4. Build Application (go build)
5. Build Docker Image
6. Push to GHCR
7. Deploy to Kind Cluster
8. Verify Deployment
```

### Required Secrets

Tambahkan di GitHub Repository Settings → Secrets:

- `KIND_CLUSTER_NAME`: devops-cluster (optional, default provided)

### Setup GitHub Container Registry

1. Go to your repository
2. Settings → Packages
3. Enable package read/write access

## 📈 Metrics yang Di-monitor

### Application Metrics
- `app_requests_total` - Total requests counter
- `app_response_time_seconds` - Response time histogram
- `app_active_connections` - Active connections gauge
- `app_version` - App version gauge

### Infrastructure Metrics
- CPU usage
- Memory usage
- Disk usage
- Container metrics (cAdvisor)

## 🎯 Alert Rules

| Alert | Condition | Severity |
|-------|-----------|----------|
| ApplicationDown | `up{job="devops-app"} == 0` | Critical |
| HighRequestRate | `rate(app_requests_total[5m]) > 100` | Warning |
| HighResponseTime | `histogram_quantile(0.95, ...) > 1s` | Warning |
| HighCPUUsage | CPU > 80% for 5min | Warning |
| HighMemoryUsage | Memory < 20% available | Warning |
| HighDiskUsage | Disk > 80% used | Warning |

## 🔧 Terraform Commands

```bash
cd terraform

# Initialize
terraform init

# Plan
terraform plan

# Apply
terraform apply

# Destroy
terraform destroy
```

## 📝 K8s Commands useful

```bash
# View pods
kubectl get pods -n devops

# View logs
kubectl logs -n devops -l app=devops-app

# Port forward ke Grafana
kubectl port-forward -n monitoring svc/prometheus-grafana 3000:3000

# View metrics
kubectl top pods -n devops

# Describe service
kubectl describe svc devops-app -n devops
```

## 🎓 Presentasi Notes

### Timeline (15 menit)
1. **Intro (2 min)** - DevOps overview + stack
2. **IaC (3 min)** - Terraform provisioning demo
3. **App (3 min)** - Go app + metrics exposure
4. **CI/CD (3 min)** - GitHub Actions workflow
5. **Monitoring (2 min)** - Grafana dashboard
6. **Alerting (2 min)** - Email alert demo

### Demo Points
- Show /metrics endpoint
- Show Grafana dashboard creation
- Trigger fake alert with load test
- Show email notification

## 📧 Contoh Email Alert

Email yang dikirim Grafana saat alert triggered:
```
Subject: [FIRING:1] ApplicationDown - devops-app

Alert: ApplicationDown
Severity: critical
Status: FIRING
Labels:
  job: devops-app
  severity: critical

Annotations:
  Application has been down for more than 1 minute

Firing: 1
```

## 🛠️ Requirements

- Go 1.21+
- Docker & Docker Compose
- Kind (Kubernetes in Docker)
- kubectl
- Terraform 1.0+
- Helm 3+

## 📄 License

MIT License