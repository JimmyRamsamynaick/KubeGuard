import React, { useState, useEffect } from 'react';
import {
  Box,
  Grid,
  Card,
  CardContent,
  Typography,
  CircularProgress,
  Alert,
  Chip,
  IconButton,
  Tooltip,
} from '@mui/material';
import {
  Security as SecurityIcon,
  Warning as WarningIcon,
  CheckCircle as HealthyIcon,
  Error as ErrorIcon,
  Refresh as RefreshIcon,
  TrendingUp as TrendingUpIcon,
} from '@mui/icons-material';
import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip as RechartsTooltip, ResponsiveContainer, PieChart, Pie, Cell, BarChart, Bar } from 'recharts';

import { useApp } from '../context/AppContext';
import { apiService } from '../services/apiService';

// Sample data for charts (will be replaced with real data)
const sampleMetricsData = [
  { time: '00:00', pods: 45, vulnerabilities: 12, alerts: 3 },
  { time: '04:00', pods: 48, vulnerabilities: 10, alerts: 2 },
  { time: '08:00', pods: 52, vulnerabilities: 15, alerts: 5 },
  { time: '12:00', pods: 49, vulnerabilities: 8, alerts: 1 },
  { time: '16:00', pods: 51, vulnerabilities: 11, alerts: 4 },
  { time: '20:00', pods: 47, vulnerabilities: 9, alerts: 2 },
];

const sampleSecurityData = [
  { name: 'Secure', value: 75, color: '#4caf50' },
  { name: 'Low Risk', value: 15, color: '#ff9800' },
  { name: 'High Risk', value: 8, color: '#f44336' },
  { name: 'Critical', value: 2, color: '#d32f2f' },
];

const sampleNamespaceData = [
  { name: 'default', pods: 12, vulnerabilities: 3 },
  { name: 'kube-system', pods: 8, vulnerabilities: 1 },
  { name: 'monitoring', pods: 6, vulnerabilities: 2 },
  { name: 'ingress', pods: 4, vulnerabilities: 0 },
  { name: 'logging', pods: 3, vulnerabilities: 1 },
];

function MetricCard({ title, value, icon, color, trend, loading }) {
  return (
    <Card sx={{ height: '100%' }}>
      <CardContent>
        <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
          <Box>
            <Typography color="textSecondary" gutterBottom variant="overline">
              {title}
            </Typography>
            {loading ? (
              <CircularProgress size={24} />
            ) : (
              <Typography variant="h4" component="div" color={color}>
                {value}
              </Typography>
            )}
            {trend && (
              <Box sx={{ display: 'flex', alignItems: 'center', mt: 1 }}>
                <TrendingUpIcon sx={{ fontSize: 16, color: trend > 0 ? 'success.main' : 'error.main', mr: 0.5 }} />
                <Typography variant="caption" color={trend > 0 ? 'success.main' : 'error.main'}>
                  {trend > 0 ? '+' : ''}{trend}%
                </Typography>
              </Box>
            )}
          </Box>
          <Box sx={{ color: color, opacity: 0.7 }}>
            {icon}
          </Box>
        </Box>
      </CardContent>
    </Card>
  );
}

function Dashboard() {
  const { state, actions } = useApp();
  const [dashboardData, setDashboardData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [lastUpdated, setLastUpdated] = useState(new Date());

  useEffect(() => {
    loadDashboardData();
    
    // Set up auto-refresh every 30 seconds
    const interval = setInterval(loadDashboardData, 30000);
    
    return () => clearInterval(interval);
  }, []);

  const loadDashboardData = async () => {
    try {
      setLoading(true);
      setError(null);
      
      // Load dashboard metrics
      const metrics = await apiService.getDashboardMetrics();
      
      // Process the metrics to calculate totals from objects
      const processedMetrics = {
        ...metrics,
        // Calculate total vulnerabilities from the object
        totalVulnerabilities: metrics.vulnerabilities ? 
          (metrics.vulnerabilities.critical || 0) + 
          (metrics.vulnerabilities.high || 0) + 
          (metrics.vulnerabilities.medium || 0) + 
          (metrics.vulnerabilities.low || 0) : 0,
        // Calculate total alerts from the object  
        totalAlerts: metrics.alerts ?
          (metrics.alerts.critical || 0) + 
          (metrics.alerts.warning || 0) + 
          (metrics.alerts.info || 0) : 0,
        // Extract critical alerts specifically
        criticalAlerts: metrics.alerts?.critical || 0
      };
      
      setDashboardData(processedMetrics);
      actions.setMetrics(processedMetrics);
      
      setLastUpdated(new Date());
    } catch (err) {
      console.error('Failed to load dashboard data:', err);
      setError(err.message);
      
      // Use sample data as fallback
      setDashboardData({
        totalPods: 52,
        healthyPods: 47,
        totalVulnerabilities: 11,
        criticalAlerts: 2,
        clusters: 1,
        namespaces: 5,
      });
    } finally {
      setLoading(false);
    }
  };

  const handleRefresh = () => {
    loadDashboardData();
  };

  if (loading && !dashboardData) {
    return (
      <Box sx={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '50vh' }}>
        <CircularProgress size={60} />
      </Box>
    );
  }

  return (
    <Box sx={{ flexGrow: 1 }}>
      {/* Header */}
      <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', mb: 3 }}>
        <Typography variant="h4" component="h1" fontWeight="bold">
          Security Dashboard
        </Typography>
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 2 }}>
          <Typography variant="body2" color="text.secondary">
            Last updated: {lastUpdated.toLocaleTimeString()}
          </Typography>
          <Tooltip title="Refresh">
            <IconButton onClick={handleRefresh} disabled={loading}>
              <RefreshIcon />
            </IconButton>
          </Tooltip>
        </Box>
      </Box>

      {/* Error Alert */}
      {error && (
        <Alert severity="warning" sx={{ mb: 3 }}>
          Failed to load real-time data. Showing sample data. Error: {error}
        </Alert>
      )}

      {/* Metrics Cards */}
      <Grid container spacing={3} sx={{ mb: 4 }}>
        <Grid item xs={12} sm={6} md={3}>
          <MetricCard
            title="Total Pods"
            value={dashboardData?.totalPods || 0}
            icon={<SecurityIcon sx={{ fontSize: 40 }} />}
            color="primary.main"
            trend={5}
            loading={loading}
          />
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <MetricCard
            title="Healthy Pods"
            value={dashboardData?.healthyPods || 0}
            icon={<HealthyIcon sx={{ fontSize: 40 }} />}
            color="success.main"
            trend={2}
            loading={loading}
          />
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <MetricCard
            title="Vulnerabilities"
            value={dashboardData?.totalVulnerabilities || 0}
            icon={<WarningIcon sx={{ fontSize: 40 }} />}
            color="warning.main"
            trend={-8}
            loading={loading}
          />
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <MetricCard
            title="Critical Alerts"
            value={dashboardData?.criticalAlerts || 0}
            icon={<ErrorIcon sx={{ fontSize: 40 }} />}
            color="error.main"
            trend={-15}
            loading={loading}
          />
        </Grid>
      </Grid>

      {/* Charts Row */}
      <Grid container spacing={3} sx={{ mb: 4 }}>
        {/* Metrics Timeline */}
        <Grid item xs={12} lg={8}>
          <Card>
            <CardContent>
              <Typography variant="h6" gutterBottom>
                Metrics Timeline (24h)
              </Typography>
              <Box sx={{ width: '100%', height: 300 }}>
                <ResponsiveContainer>
                  <LineChart data={sampleMetricsData}>
                    <CartesianGrid strokeDasharray="3 3" />
                    <XAxis dataKey="time" />
                    <YAxis />
                    <RechartsTooltip />
                    <Line type="monotone" dataKey="pods" stroke="#1976d2" strokeWidth={2} />
                    <Line type="monotone" dataKey="vulnerabilities" stroke="#ff9800" strokeWidth={2} />
                    <Line type="monotone" dataKey="alerts" stroke="#f44336" strokeWidth={2} />
                  </LineChart>
                </ResponsiveContainer>
              </Box>
            </CardContent>
          </Card>
        </Grid>

        {/* Security Status */}
        <Grid item xs={12} lg={4}>
          <Card>
            <CardContent>
              <Typography variant="h6" gutterBottom>
                Security Status
              </Typography>
              <Box sx={{ width: '100%', height: 300 }}>
                <ResponsiveContainer>
                  <PieChart>
                    <Pie
                      data={sampleSecurityData}
                      cx="50%"
                      cy="50%"
                      innerRadius={60}
                      outerRadius={100}
                      paddingAngle={5}
                      dataKey="value"
                    >
                      {sampleSecurityData.map((entry, index) => (
                        <Cell key={`cell-${index}`} fill={entry.color} />
                      ))}
                    </Pie>
                    <RechartsTooltip />
                  </PieChart>
                </ResponsiveContainer>
              </Box>
              <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 1, mt: 2 }}>
                {sampleSecurityData.map((item) => (
                  <Chip
                    key={item.name}
                    label={`${item.name}: ${item.value}%`}
                    size="small"
                    sx={{ backgroundColor: item.color, color: 'white' }}
                  />
                ))}
              </Box>
            </CardContent>
          </Card>
        </Grid>
      </Grid>

      {/* Namespace Overview */}
      <Grid container spacing={3}>
        <Grid item xs={12}>
          <Card>
            <CardContent>
              <Typography variant="h6" gutterBottom>
                Namespace Overview
              </Typography>
              <Box sx={{ width: '100%', height: 300 }}>
                <ResponsiveContainer>
                  <BarChart data={sampleNamespaceData}>
                    <CartesianGrid strokeDasharray="3 3" />
                    <XAxis dataKey="name" />
                    <YAxis />
                    <RechartsTooltip />
                    <Bar dataKey="pods" fill="#1976d2" />
                    <Bar dataKey="vulnerabilities" fill="#f44336" />
                  </BarChart>
                </ResponsiveContainer>
              </Box>
            </CardContent>
          </Card>
        </Grid>
      </Grid>
    </Box>
  );
}

export default Dashboard;