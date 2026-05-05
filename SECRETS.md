# GitHub Secrets Setup

This document lists all GitHub Secrets that need to be configured for the CI/CD pipeline.

## Required Secrets

### 1. Discord Webhook (Optional)
- **Name**: `DISCORD_WEBHOOK`
- **Value**: Discord webhook URL for pipeline notifications
- **How to get**:
  1. Server Settings → Integrations → Webhooks
  2. Create new webhook, select channel
  3. Copy webhook URL

### 2. Slack Webhook (Optional)
- **Name**: `SLACK_WEBHOOK`
- **Value**: Slack webhook URL for pipeline notifications
- **How to get**:
  1. Create incoming webhook at your Slack workspace
  2. Select channel for notifications
  3. Copy webhook URL

### 3. Grafana Password
- **Name**: `GRAFANA_PASSWORD`
- **Value**: Password for Grafana admin (default: `admin123`)
- **Purpose**: Used in CI/CD to access Grafana dashboard

### 4. Gmail App Password (For Email Alerts)
- **Name**: `GMAIL_APP_PASSWORD`
- **Value**: Gmail App Password
- **How to get**:
  1. Enable 2-Factor Authentication on Google Account
  2. Go to https://myaccount.google.com/apppasswords
  3. Create new app password for "Mail"
  4. Use this 16-character password

## Optional Secrets

### 5. SonarQube Token (if using code analysis)
- **Name**: `SONAR_TOKEN`
- **Value**: SonarQube authentication token

### 6. Container Registry Tokens
- **Name**: `DOCKER_USERNAME`, `DOCKER_PASSWORD`
- **Value**: Docker Hub credentials (if not using GHCR)

## How to Add Secrets

1. Go to your GitHub Repository
2. Settings → Secrets and variables → Actions
3. Click "New repository secret"
4. Add name and value
5. Click "Add secret"

## Environment Variables

These are set automatically by GitHub Actions:
- `GITHUB_TOKEN` - Automatic, used for GitHub operations
- `GITHUB_SHA` - Current commit SHA
- `GITHUB_REF` - Current branch/tag
- `GITHUB_ACTOR` - Username who triggered the workflow

## Example: Setting up Gmail for Alerts

### Step 1: Enable 2FA
1. Go to https://myaccount.google.com/security
2. Enable 2-Step Verification

### Step 2: Create App Password
1. Go to https://myaccount.google.com/apppasswords
2. Select "Mail" as the app
3. Select "Other (Custom name)" as device
4. Enter name: "Grafana Alerts"
5. Copy the 16-character password

### Step 3: Add to GitHub
1. Add secret `GMAIL_APP_PASSWORD` with the password

### Step 4: Update alertmanager.yml
```yaml
global:
  smtp_auth_password: 'your-app-password-from-step-2'
```

## Testing Secrets

You can test secrets in workflow_dispatch:
1. Go to Actions → CI/CD Pipeline
2. Click "Run workflow"
3. Select environment and run