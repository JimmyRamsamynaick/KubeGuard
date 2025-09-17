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
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Paper,
  LinearProgress,
} from '@mui/material';
import {
  Refresh as RefreshIcon,
  CheckCircle as HealthyIcon,
  Error as ErrorIcon,
  Warning as WarningIcon,
  Storage as StorageIcon,
  Memory as MemoryIcon,
  Speed as CpuIcon,
} from '@mui/icons-material';

import { useApp } from '../context/AppContext';
import { apiService } from '../services/apiService';

// Sample data for demonstration
const sampleClusterData = {
  name: 'production-cluster',
  version: 'v1.28.2',
  status: 'healthy',
  nodes: 5,
  pods: 52,
  namespaces: 8,
  services: 23,
  deployments: 15,
  cpu: { used: 65, total: 100 },
  memory: { used: 78, total: 100 },
  storage: { used: 45, total: 100 },
};

const sampleNamespaces = [
  { name: 'default', pods: 12, services: 5, status: 'healthy' },
  { name: 'kube-system', pods: 8, services: 3, status: 'healthy' },
  { name: 'monitoring', pods: 6, services: 4, status: 'warning' },
  { name: 'ingress-nginx', pods: 4, services: 2, status: 'healthy' },
  { name: 'logging', pods: 3, services: 1, status: 'healthy' },
  { name: 'cert-manager', pods: 2, services: 1, status: 'healthy' },
  { name: 'argocd', pods: 5, services: 3, status: 'healthy' },
  { name: 'prometheus', pods: 4, services: 2, status: 'warning' },
];

const sampleNodes = [
  { name: 'node-1', status: 'Ready', cpu: 45, memory: 67, pods: 12, role: 'master' },
  { name: 'node-2', status: 'Ready', cpu: 78, memory: 82, pods: 15, role: 'worker' },
  { name: 'node-3', status: 'Ready', cpu: 56, memory: 71, pods: 11, role: 'worker' },
  { name: 'node-4', status: 'Ready', cpu: 89, memory: 94, pods: 8, role: 'worker' },
  { name: 'node-5', status: 'NotReady', cpu: 0, memory: 0, pods: 0, role: 'worker' },
];

function ResourceCard({ title, used, total, icon, color }) {
  const percentage = (used / total) * 100;
  
  return (
    <Card>
      <CardContent>
        <Box sx={{ display: 'flex', alignItems: 'center', mb: 2 }}>
          <Box sx={{ color: color, mr: 1 }}>
            {icon}
          </Box>
          <Typography variant="h6">{title}</Typography>
        </Box>
        <Typography variant="h4" color={color} gutterBottom>
          {percentage.toFixed(1)}%
        </Typography>
        <LinearProgress
          variant="determinate"
          value={percentage}
          sx={{
            height: 8,
            borderRadius: 4,
            backgroundColor: 'grey.200',
            '& .MuiLinearProgress-bar': {
              backgroundColor: color,
            },
          }}
        />
        <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>
          {used} / {total} {title.toLowerCase()}
        </Typography>
      </CardContent>
    </Card>
  );
}

function StatusChip({ status }) {
  const getStatusProps = (status) => {
    switch (status.toLowerCase()) {
      case 'healthy':
      case 'ready':
        return { color: 'success', icon: <HealthyIcon /> };
      case 'warning':
        return { color: 'warning', icon: <WarningIcon /> };
      case 'error':
      case 'notready':
        return { color: 'error', icon: <ErrorIcon /> };
      default:
        return { color: 'default', icon: null };
    }
  };

  const { color, icon } = getStatusProps(status);
  
  return (
    <Chip
      label={status}
      color={color}
      size="small"
      icon={icon}
      variant="outlined"
    />
  );
}

function Clusters() {
  const { state } = useApp();
  const [clusterData, setClusterData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [lastUpdated, setLastUpdated] = useState(new Date());

  useEffect(() => {
    loadClusterData();
    
    // Set up auto-refresh every 30 seconds
    const interval = setInterval(loadClusterData, 30000);
    
    return () => clearInterval(interval);
  }, []);

  const loadClusterData = async () => {
    try {
      setLoading(true);
      setError(null);
      
      // Load cluster information
      const clusterInfo = await apiService.getClusterInfo();
      const namespaces = await apiService.getNamespaces();
      
      setClusterData({
        cluster: clusterInfo,
        namespaces: namespaces,
        nodes: sampleNodes, // This would come from API
      });
      
      setLastUpdated(new Date());
    } catch (err) {
      console.error('Failed to load cluster data:', err);
      setError(err.message);
      
      // Use sample data as fallback
      setClusterData({
        cluster: sampleClusterData,
        namespaces: sampleNamespaces,
        nodes: sampleNodes,
      });
    } finally {
      setLoading(false);
    }
  };

  const handleRefresh = () => {
    loadClusterData();
  };

  if (loading && !clusterData) {
    return (
      <Box sx={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '50vh' }}>
        <CircularProgress size={60} />
      </Box>
    );
  }

  const cluster = clusterData?.cluster || sampleClusterData;

  return (
    <Box sx={{ flexGrow: 1 }}>
      {/* Header */}
      <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', mb: 3 }}>
        <Typography variant="h4" component="h1" fontWeight="bold">
          Cluster Overview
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

      {/* Cluster Info Card */}
      <Card sx={{ mb: 3 }}>
        <CardContent>
          <Grid container spacing={3}>
            <Grid item xs={12} md={6}>
              <Typography variant="h5" gutterBottom>
                {cluster.name}
              </Typography>
              <Box sx={{ display: 'flex', gap: 1, mb: 2 }}>
                <Chip label={`Version: ${cluster.version}`} variant="outlined" />
                <StatusChip status={cluster.status} />
              </Box>
              <Typography variant="body1" color="text.secondary">
                Kubernetes cluster with {cluster.nodes} nodes running {cluster.pods} pods
                across {cluster.namespaces} namespaces.
              </Typography>
            </Grid>
            <Grid item xs={12} md={6}>
              <Grid container spacing={2}>
                <Grid item xs={4}>
                  <Box sx={{ textAlign: 'center' }}>
                    <Typography variant="h4" color="primary">
                      {cluster.nodes}
                    </Typography>
                    <Typography variant="body2" color="text.secondary">
                      Nodes
                    </Typography>
                  </Box>
                </Grid>
                <Grid item xs={4}>
                  <Box sx={{ textAlign: 'center' }}>
                    <Typography variant="h4" color="primary">
                      {cluster.pods}
                    </Typography>
                    <Typography variant="body2" color="text.secondary">
                      Pods
                    </Typography>
                  </Box>
                </Grid>
                <Grid item xs={4}>
                  <Box sx={{ textAlign: 'center' }}>
                    <Typography variant="h4" color="primary">
                      {cluster.services}
                    </Typography>
                    <Typography variant="body2" color="text.secondary">
                      Services
                    </Typography>
                  </Box>
                </Grid>
              </Grid>
            </Grid>
          </Grid>
        </CardContent>
      </Card>

      {/* Resource Usage */}
      <Grid container spacing={3} sx={{ mb: 4 }}>
        <Grid item xs={12} md={4}>
          <ResourceCard
            title="CPU"
            used={cluster.cpu.used}
            total={cluster.cpu.total}
            icon={<CpuIcon />}
            color="#1976d2"
          />
        </Grid>
        <Grid item xs={12} md={4}>
          <ResourceCard
            title="Memory"
            used={cluster.memory.used}
            total={cluster.memory.total}
            icon={<MemoryIcon />}
            color="#ff9800"
          />
        </Grid>
        <Grid item xs={12} md={4}>
          <ResourceCard
            title="Storage"
            used={cluster.storage.used}
            total={cluster.storage.total}
            icon={<StorageIcon />}
            color="#4caf50"
          />
        </Grid>
      </Grid>

      {/* Tables Row */}
      <Grid container spacing={3}>
        {/* Namespaces Table */}
        <Grid item xs={12} lg={6}>
          <Card>
            <CardContent>
              <Typography variant="h6" gutterBottom>
                Namespaces
              </Typography>
              <TableContainer>
                <Table size="small">
                  <TableHead>
                    <TableRow>
                      <TableCell>Name</TableCell>
                      <TableCell align="right">Pods</TableCell>
                      <TableCell align="right">Services</TableCell>
                      <TableCell align="center">Status</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {(clusterData?.namespaces || sampleNamespaces).map((namespace) => (
                      <TableRow key={namespace.name}>
                        <TableCell component="th" scope="row">
                          {namespace.name}
                        </TableCell>
                        <TableCell align="right">{namespace.pods}</TableCell>
                        <TableCell align="right">{namespace.services}</TableCell>
                        <TableCell align="center">
                          <StatusChip status={namespace.status} />
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </TableContainer>
            </CardContent>
          </Card>
        </Grid>

        {/* Nodes Table */}
        <Grid item xs={12} lg={6}>
          <Card>
            <CardContent>
              <Typography variant="h6" gutterBottom>
                Nodes
              </Typography>
              <TableContainer>
                <Table size="small">
                  <TableHead>
                    <TableRow>
                      <TableCell>Name</TableCell>
                      <TableCell align="center">Role</TableCell>
                      <TableCell align="right">CPU%</TableCell>
                      <TableCell align="right">Memory%</TableCell>
                      <TableCell align="center">Status</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {(clusterData?.nodes || sampleNodes).map((node) => (
                      <TableRow key={node.name}>
                        <TableCell component="th" scope="row">
                          {node.name}
                        </TableCell>
                        <TableCell align="center">
                          <Chip
                            label={node.role}
                            size="small"
                            color={node.role === 'master' ? 'primary' : 'default'}
                            variant="outlined"
                          />
                        </TableCell>
                        <TableCell align="right">{node.cpu}%</TableCell>
                        <TableCell align="right">{node.memory}%</TableCell>
                        <TableCell align="center">
                          <StatusChip status={node.status} />
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </TableContainer>
            </CardContent>
          </Card>
        </Grid>
      </Grid>
    </Box>
  );
}

export default Clusters;