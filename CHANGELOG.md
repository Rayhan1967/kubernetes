# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [1.0.0] - 2024-01-01

### Added
- Initial release
- Go application with Prometheus metrics
- Multi-stage Docker build
- Kubernetes manifests with HPA, Ingress, RBAC
- Prometheus + Grafana monitoring stack
- Alertmanager with email notifications
- Terraform scripts for Kind cluster provisioning
- GitHub Actions CI/CD pipeline
- Docker Compose for local development
- Load testing script
- ServiceMonitor for Prometheus Operator

### Features
- Application metrics: requests, response time, connections
- Infrastructure metrics via Node Exporter
- Container metrics via cAdvisor
- Kubernetes cluster metrics
- Alerting rules for application, infrastructure, and Kubernetes
- Recording rules for optimized queries
- Rolling update deployment strategy
- Pod anti-affinity for high availability
- Security context and PSP restrictions

### CI/CD
- Code linting with golangci-lint
- Unit tests with coverage
- Docker image build with multi-platform support
- Vulnerability scanning with Trivy
- Container registry push to GHCR
- Automatic deployment to Kind cluster
- Discord and Slack notifications