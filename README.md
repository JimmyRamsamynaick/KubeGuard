# 🛡️ KubeGuard

**Plateforme de sécurité et monitoring Kubernetes avec détection d'anomalies**

[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org)
[![React](https://img.shields.io/badge/React-18+-61DAFB.svg)](https://reactjs.org)
[![Kubernetes](https://img.shields.io/badge/Kubernetes-1.25+-326CE5.svg)](https://kubernetes.io)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

## 🎯 Objectif

KubeGuard est une solution complète de sécurité et monitoring pour clusters Kubernetes qui combine :
- **Analyse de sécurité** des pods et images de conteneurs
- **Détection d'anomalies** en temps réel via machine learning
- **Monitoring avancé** avec dashboard interactif
- **Gestion des politiques** de sécurité automatisée
- **Conformité** aux standards de sécurité (CIS Kubernetes Benchmark)

## ✨ Fonctionnalités

### 🔐 Sécurité
- **Scanner de vulnérabilités** : Analyse automatique des images et pods
- **Détection d'anomalies** : ML pour identifier les comportements suspects
- **Policy Engine** : Gestion automatisée des NetworkPolicies et PodSecurityPolicies
- **Compliance Dashboard** : Vérification CIS Kubernetes Benchmark
- **Incident Response** : Alertes et réponses automatiques

### 📊 Monitoring
- **Dashboard temps réel** : Interface React moderne avec graphiques interactifs
- **Métriques avancées** : CPU, mémoire, réseau, stockage par namespace/pod
- **Alerting intelligent** : Notifications multi-canaux (Slack, Teams, Email)
- **Audit Trail** : Traçabilité complète des événements de sécurité

### 🚀 DevOps
- **Multi-cluster** : Support de plusieurs clusters Kubernetes
- **Helm Charts** : Déploiement simplifié via Helm
- **Operators** : Custom Resource Definitions pour l'automatisation
- **CI/CD Integration** : Intégration avec pipelines DevOps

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