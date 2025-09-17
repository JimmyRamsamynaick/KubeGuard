# KubeGuard

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)
[![Go Report Card](https://goreportcard.com/badge/github.com/kubeguard/kubeguard)](https://goreportcard.com/report/github.com/kubeguard/kubeguard)
[![Docker Pulls](https://img.shields.io/docker/pulls/kubeguard/api)](https://hub.docker.com/r/kubeguard/api)
[![Kubernetes](https://img.shields.io/badge/Kubernetes-1.20+-blue.svg)](https://kubernetes.io/)

KubeGuard is a comprehensive Kubernetes security monitoring and anomaly detection platform that provides real-time security scanning, vulnerability assessment, and intelligent anomaly detection using machine learning algorithms.

## 🚀 Features

### Security Monitoring
- **Real-time Vulnerability Scanning**: Continuous scanning of container images, configurations, and runtime environments
- **Policy Compliance**: Built-in security policies based on CIS Kubernetes Benchmark and industry best practices
- **Network Security**: Analysis of network policies, service mesh configurations, and traffic patterns
- **RBAC Analysis**: Comprehensive role-based access control monitoring and recommendations

### Anomaly Detection
- **Machine Learning Models**: Advanced ML algorithms including Isolation Forest, LSTM, and Autoencoders
- **Statistical Analysis**: Real-time statistical anomaly detection with adaptive thresholds
- **Multi-dimensional Monitoring**: CPU, memory, network, and custom metrics analysis
- **Ensemble Methods**: Combining multiple detection algorithms for improved accuracy

### Dashboard & Visualization
- **Interactive Web UI**: Modern React-based dashboard with real-time updates
- **Comprehensive Metrics**: Visual representation of security posture and anomalies
- **Alert Management**: Centralized alert handling with multiple notification channels
- **Historical Analysis**: Trend analysis and historical data visualization

### Integration & Deployment
- **Kubernetes Native**: Designed specifically for Kubernetes environments
- **Helm Charts**: Easy deployment using Helm package manager
- **API-First**: RESTful API for integration with existing tools
- **Scalable Architecture**: Microservices-based design for high availability

## 📋 Prerequisites

- Kubernetes cluster (v1.20+)
- Helm 3.0+
- kubectl configured to access your cluster
- PostgreSQL (can be deployed with the chart)
- Redis (can be deployed with the chart)

## 🛠️ Installation

### Quick Start with Helm

1. **Add the KubeGuard Helm repository:**
```bash
helm repo add kubeguard https://charts.kubeguard.io
helm repo update
```

2. **Install KubeGuard:**
```bash
helm install kubeguard kubeguard/kubeguard \
  --namespace kubeguard \
  --create-namespace
```

3. **Access the dashboard:**
```bash
kubectl port-forward -n kubeguard svc/kubeguard-web 8080:80
```

Open your browser to `http://localhost:8080`

### Custom Installation

1. **Clone the repository:**
```bash
git clone https://github.com/kubeguard/kubeguard.git
cd kubeguard
```

2. **Customize values:**
```bash
cp deployments/helm/kubeguard/values.yaml my-values.yaml
# Edit my-values.yaml according to your needs
```

3. **Install with custom values:**
```bash
helm install kubeguard ./deployments/helm/kubeguard \
  --namespace kubeguard \
  --create-namespace \
  --values my-values.yaml
```

### Manual Kubernetes Deployment

For environments without Helm:

```bash
kubectl apply -f deployments/kubernetes/
```

## ⚙️ Configuration

### Basic Configuration

The main configuration is done through Helm values. Key configuration options:

```yaml
# API Configuration
api:
  replicaCount: 2
  resources:
    requests:
      cpu: 500m
      memory: 512Mi
    limits:
      cpu: 1000m
      memory: 1Gi

# Anomaly Detection Configuration
anomalyDetector:
  config:
    models:
      isolationForest:
        enabled: true
        numTrees: 100
      lstm:
        enabled: true
        windowSize: 10
      autoencoder:
        enabled: true

# Database Configuration
postgresql:
  enabled: true
  auth:
    database: kubeguard
    username: kubeguard
```

### Security Configuration

```yaml
# Security settings
api:
  config:
    security:
      jwtSecret: "your-secure-jwt-secret"
      encryptionKey: "your-32-char-encryption-key"

# RBAC Configuration
rbac:
  create: true
  rules:
    - apiGroups: [""]
      resources: ["pods", "nodes", "services"]
      verbs: ["get", "list", "watch"]
```

### Monitoring Configuration

```yaml
# Enable monitoring
monitoring:
  enabled: true
  serviceMonitor:
    enabled: true
    interval: 30s

# Alerting configuration
alerting:
  enabled: true
  slack:
    enabled: true
    channel: "#security-alerts"
    token: "xoxb-your-slack-token"
```

## 📊 Usage

### Web Dashboard

The KubeGuard web dashboard provides:

1. **Overview Dashboard**: Real-time security metrics and system health
2. **Clusters View**: Multi-cluster monitoring and management
3. **Security Scans**: Vulnerability reports and compliance status
4. **Anomaly Detection**: ML-powered anomaly alerts and analysis
5. **Settings**: Configuration management and system preferences

### API Usage

KubeGuard provides a comprehensive REST API:

```bash
# Get cluster information
curl -H "Authorization: Bearer $TOKEN" \
  http://kubeguard-api:8080/api/v1/cluster/info

# Get security scan results
curl -H "Authorization: Bearer $TOKEN" \
  http://kubeguard-api:8080/api/v1/security/scans

# Get anomaly detection results
curl -H "Authorization: Bearer $TOKEN" \
  http://kubeguard-api:8080/api/v1/anomalies?since=1h
```

### CLI Integration

Use kubectl to interact with KubeGuard resources:

```bash
# Check KubeGuard status
kubectl get pods -n kubeguard

# View logs
kubectl logs -n kubeguard deployment/kubeguard-api

# Access configuration
kubectl get configmap -n kubeguard kubeguard-config -o yaml
```

## 🔧 Development

### Prerequisites

- Go 1.19+
- Node.js 16+
- Docker
- Kubernetes cluster (minikube, kind, or cloud)

### Building from Source

1. **Clone and build the API:**
```bash
git clone https://github.com/kubeguard/kubeguard.git
cd kubeguard

# Build the API server
go mod download
go build -o bin/kubeguard-api cmd/api/main.go

# Build the scanner
go build -o bin/kubeguard-scanner cmd/scanner/main.go

# Build the anomaly detector
go build -o bin/kubeguard-anomaly-detector cmd/anomaly-detector/main.go
```

2. **Build the web UI:**
```bash
cd web
npm install
npm run build
```

3. **Build Docker images:**
```bash
# Build API image
docker build -t kubeguard/api:dev -f build/api/Dockerfile .

# Build web image
docker build -t kubeguard/web:dev -f build/web/Dockerfile .

# Build scanner image
docker build -t kubeguard/scanner:dev -f build/scanner/Dockerfile .
```

### Running Locally

1. **Start dependencies:**
```bash
# Start PostgreSQL and Redis
docker-compose -f deployments/docker-compose.dev.yml up -d
```

2. **Run the API server:**
```bash
export DATABASE_URL="postgres://kubeguard:password@localhost:5432/kubeguard?sslmode=disable"
export REDIS_URL="redis://localhost:6379/0"
./bin/kubeguard-api
```

3. **Run the web UI:**
```bash
cd web
npm start
```

### Testing

```bash
# Run unit tests
go test ./...

# Run integration tests
go test -tags=integration ./...

# Run web tests
cd web
npm test
```

### Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📈 Monitoring & Observability

### Metrics

KubeGuard exposes Prometheus metrics on port 9090:

- `kubeguard_scans_total`: Total number of security scans
- `kubeguard_vulnerabilities_found`: Number of vulnerabilities detected
- `kubeguard_anomalies_detected`: Number of anomalies detected
- `kubeguard_api_requests_total`: API request metrics

### Logging

Structured logging is available in JSON format:

```bash
# View API logs
kubectl logs -n kubeguard deployment/kubeguard-api

# View scanner logs
kubectl logs -n kubeguard deployment/kubeguard-scanner

# View anomaly detector logs
kubectl logs -n kubeguard deployment/kubeguard-anomaly-detector
```

### Health Checks

Health check endpoints:

- `/health`: Basic health check
- `/ready`: Readiness probe
- `/metrics`: Prometheus metrics

## 🔒 Security

### Security Policies

KubeGuard implements several security best practices:

- Non-root container execution
- Read-only root filesystem
- Security contexts and capabilities dropping
- Network policies for traffic isolation
- RBAC with minimal required permissions

### Vulnerability Reporting

Please report security vulnerabilities to security@kubeguard.io. Do not create public issues for security vulnerabilities.

## 📚 Documentation

- [API Documentation](docs/api.md)
- [Configuration Reference](docs/configuration.md)
- [Deployment Guide](docs/deployment.md)
- [Troubleshooting](docs/troubleshooting.md)
- [Architecture Overview](docs/architecture.md)

## 🤝 Community

- [GitHub Discussions](https://github.com/kubeguard/kubeguard/discussions)
- [Slack Channel](https://kubeguard.slack.com)
- [Twitter](https://twitter.com/kubeguard)

## 🏗️ Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Frontend      │    │   API Gateway   │    │   Backend       │
│   React + TS    │◄──►│   Go + Gin      │◄──►│   Microservices │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │
                                ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   PostgreSQL    │    │   Redis Cache   │    │   NATS Queue    │
│   Metadata      │    │   Sessions      │    │   Events        │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │
                                ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Prometheus    │    │   Grafana       │    │   Kubernetes    │
│   Metrics       │    │   Dashboards    │    │   Clusters      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## 🛠️ Stack Technique

### Backend
- **Go 1.21+** : API REST haute performance
- **Gin Framework** : Router HTTP rapide
- **gRPC** : Communication inter-services
- **PostgreSQL** : Base de données principale
- **Redis** : Cache et sessions
- **NATS** : Message queue

### Frontend
- **React 18** : Interface utilisateur moderne
- **TypeScript** : Typage statique
- **Material-UI** : Composants UI
- **Chart.js** : Visualisations de données
- **WebSocket** : Mises à jour temps réel

### Infrastructure
- **Kubernetes 1.25+** : Orchestration
- **Helm 3** : Gestionnaire de packages
- **Istio** : Service mesh (optionnel)
- **Prometheus** : Monitoring
- **Grafana** : Dashboards

## 🚀 Installation

### Prérequis
- Kubernetes cluster (1.25+)
- Helm 3.0+
- kubectl configuré

### Installation via Helm

```bash
# Ajouter le repository Helm
helm repo add kubeguard https://jimmyramsamynaick.github.io/kubeguard

# Installer KubeGuard
helm install kubeguard kubeguard/kubeguard \
  --namespace kubeguard-system \
  --create-namespace \
  --set ingress.enabled=true \
  --set ingress.host=kubeguard.example.com
```

### Installation manuelle

```bash
# Cloner le repository
git clone https://github.com/JimmyRamsamynaick/KubeGuard.git
cd KubeGuard

# Déployer avec kubectl
kubectl apply -f deployments/kubernetes/
```

## 📖 Usage

### Interface Web
Accédez au dashboard via : `https://kubeguard.example.com`

### API REST
```bash
# Obtenir les métriques de sécurité
curl -X GET "https://api.kubeguard.example.com/v1/security/metrics"

# Scanner un namespace
curl -X POST "https://api.kubeguard.example.com/v1/scan/namespace/default"
```

### CLI (kubeguard-cli)
```bash
# Scanner un cluster
kubeguard scan cluster --cluster-name production

# Générer un rapport de conformité
kubeguard compliance report --format pdf
```

## 🔧 Configuration

### Variables d'environnement
```bash
# Base de données
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_DB=kubeguard
POSTGRES_USER=kubeguard
POSTGRES_PASSWORD=secure_password

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379

# Kubernetes
KUBECONFIG=/path/to/kubeconfig
```

### Configuration Helm
```yaml
# values.yaml
replicaCount: 3

database:
  host: postgres.kubeguard-system.svc.cluster.local
  port: 5432
  name: kubeguard

redis:
  host: redis.kubeguard-system.svc.cluster.local
  port: 6379

ingress:
  enabled: true
  host: kubeguard.example.com
  tls: true
```

## 🧪 Tests

```bash
# Tests unitaires
make test

# Tests d'intégration
make test-integration

# Tests de performance
make test-performance
```

## 📊 Monitoring

KubeGuard expose des métriques Prometheus sur `/metrics` :

- `kubeguard_vulnerabilities_total` : Nombre total de vulnérabilités détectées
- `kubeguard_anomalies_detected` : Anomalies détectées par heure
- `kubeguard_compliance_score` : Score de conformité par cluster
- `kubeguard_scan_duration_seconds` : Durée des scans de sécurité

## 🤝 Contribution

1. Fork le projet
2. Créer une branche feature (`git checkout -b feature/amazing-feature`)
3. Commit les changements (`git commit -m 'Add amazing feature'`)
4. Push vers la branche (`git push origin feature/amazing-feature`)
5. Ouvrir une Pull Request

## 📄 Licence

Ce projet est sous licence MIT. Voir le fichier [LICENSE](LICENSE) pour plus de détails.

## 👨‍💻 Auteur

**Jimmy Ramsamynaick**
- Email: jimmyramsamynaick@gmail.com
- GitHub: [@JimmyRamsamynaick](https://github.com/JimmyRamsamynaick)

## ⚠️ Avertissement

KubeGuard est conçu pour améliorer la sécurité de vos clusters Kubernetes. Utilisez-le de manière responsable et conformément aux politiques de sécurité de votre organisation.