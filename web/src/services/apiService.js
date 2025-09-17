import axios from 'axios';

// Create axios instance with default config
const api = axios.create({
  baseURL: process.env.REACT_APP_API_URL || 'http://localhost:8080/api',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request interceptor
api.interceptors.request.use(
  (config) => {
    // Add auth token if available
    const token = localStorage.getItem('kubeguard_token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Response interceptor
api.interceptors.response.use(
  (response) => {
    return response.data;
  },
  (error) => {
    // Handle common errors
    if (error.response?.status === 401) {
      localStorage.removeItem('kubeguard_token');
      window.location.href = '/login';
    }
    
    const errorMessage = error.response?.data?.message || error.message || 'An error occurred';
    return Promise.reject(new Error(errorMessage));
  }
);

// API Service class
class ApiService {
  // Cluster endpoints
  async getClusterInfo() {
    return api.get('/cluster/info');
  }

  async getClusterHealth() {
    return api.get('/cluster/health');
  }

  async getClusters() {
    return api.get('/clusters');
  }

  async getCluster(id) {
    return api.get(`/clusters/${id}`);
  }

  // Namespace endpoints
  async getNamespaces() {
    return api.get('/namespaces');
  }

  async getNamespace(name) {
    return api.get(`/namespaces/${name}`);
  }

  async getNamespacePods(namespace) {
    return api.get(`/namespaces/${namespace}/pods`);
  }

  // Pod endpoints
  async getPods(namespace = '') {
    const url = namespace ? `/pods?namespace=${namespace}` : '/pods';
    return api.get(url);
  }

  async getPod(namespace, name) {
    return api.get(`/pods/${namespace}/${name}`);
  }

  async getPodLogs(namespace, name, options = {}) {
    const params = new URLSearchParams(options);
    return api.get(`/pods/${namespace}/${name}/logs?${params}`);
  }

  // Security scan endpoints
  async getSecurityScans(limit = 50) {
    return api.get(`/security/scans?limit=${limit}`);
  }

  async getSecurityScan(id) {
    return api.get(`/security/scans/${id}`);
  }

  async triggerSecurityScan(namespace = '') {
    const data = namespace ? { namespace } : {};
    return api.post('/security/scan', data);
  }

  async getVulnerabilities(severity = '', limit = 100) {
    const params = new URLSearchParams();
    if (severity) params.append('severity', severity);
    if (limit) params.append('limit', limit.toString());
    
    return api.get(`/security/vulnerabilities?${params}`);
  }

  // Alert endpoints
  async getAlerts(limit = 100) {
    return api.get(`/alerts?limit=${limit}`);
  }

  async getAlert(id) {
    return api.get(`/alerts/${id}`);
  }

  async acknowledgeAlert(id) {
    return api.put(`/alerts/${id}/acknowledge`);
  }

  async resolveAlert(id) {
    return api.put(`/alerts/${id}/resolve`);
  }

  // Dashboard metrics
  async getDashboardMetrics() {
    return api.get('/dashboard/metrics');
  }

  async getMetricsHistory(metric, timeRange = '1h') {
    return api.get(`/metrics/${metric}?range=${timeRange}`);
  }

  // Policy violations
  async getPolicyViolations(limit = 50) {
    return api.get(`/security/violations?limit=${limit}`);
  }

  async getPolicyViolation(id) {
    return api.get(`/security/violations/${id}`);
  }

  // Audit logs
  async getAuditLogs(limit = 100) {
    return api.get(`/audit/logs?limit=${limit}`);
  }

  async getAuditLog(id) {
    return api.get(`/audit/logs/${id}`);
  }

  // Settings endpoints
  async getSettings() {
    return api.get('/settings');
  }

  async updateSettings(settings) {
    return api.put('/settings', settings);
  }

  // Health check
  async healthCheck() {
    return api.get('/health');
  }

  // Export data
  async exportData(type, format = 'json') {
    const response = await api.get(`/export/${type}?format=${format}`, {
      responseType: 'blob',
    });
    return response;
  }

  // Search
  async search(query, type = 'all') {
    return api.get(`/search?q=${encodeURIComponent(query)}&type=${type}`);
  }
}

// Create and export singleton instance
export const apiService = new ApiService();
export default apiService;