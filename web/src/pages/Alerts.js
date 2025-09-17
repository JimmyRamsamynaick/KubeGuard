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
  Button,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Paper,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField,
  MenuItem,
  FormControl,
  InputLabel,
  Select,
  List,
  ListItem,
  ListItemText,
  ListItemIcon,
  Divider,
  Badge,
} from '@mui/material';
import {
  Refresh as RefreshIcon,
  Notifications as NotificationsIcon,
  Warning as WarningIcon,
  Error as ErrorIcon,
  Info as InfoIcon,
  CheckCircle as CheckIcon,
  Visibility as ViewIcon,
  Delete as DeleteIcon,
  MarkEmailRead as MarkReadIcon,
  FilterList as FilterIcon,
  Clear as ClearIcon,
} from '@mui/icons-material';

import { useApp } from '../context/AppContext';
import { apiService } from '../services/apiService';

// Sample alerts data
const sampleAlerts = [
  {
    id: 1,
    title: 'High CPU Usage Detected',
    message: 'Pod nginx-deployment-abc123 in namespace default is using 95% CPU',
    severity: 'warning',
    timestamp: new Date(Date.now() - 300000), // 5 minutes ago
    source: 'monitoring',
    namespace: 'default',
    pod: 'nginx-deployment-abc123',
    status: 'active',
    acknowledged: false,
  },
  {
    id: 2,
    title: 'Security Vulnerability Found',
    message: 'Critical CVE-2023-1234 detected in nginx:1.20 image',
    severity: 'critical',
    timestamp: new Date(Date.now() - 600000), // 10 minutes ago
    source: 'security-scanner',
    namespace: 'default',
    pod: 'nginx-deployment-abc123',
    status: 'active',
    acknowledged: false,
  },
  {
    id: 3,
    title: 'Pod Restart Loop',
    message: 'Pod app-pod-def456 has restarted 5 times in the last 10 minutes',
    severity: 'error',
    timestamp: new Date(Date.now() - 900000), // 15 minutes ago
    source: 'kubernetes',
    namespace: 'default',
    pod: 'app-pod-def456',
    status: 'active',
    acknowledged: true,
  },
  {
    id: 4,
    title: 'Memory Usage Warning',
    message: 'Node worker-1 memory usage is at 85%',
    severity: 'warning',
    timestamp: new Date(Date.now() - 1200000), // 20 minutes ago
    source: 'monitoring',
    namespace: 'kube-system',
    pod: null,
    status: 'resolved',
    acknowledged: true,
  },
  {
    id: 5,
    title: 'Network Policy Violation',
    message: 'Unauthorized network connection attempt blocked',
    severity: 'info',
    timestamp: new Date(Date.now() - 1800000), // 30 minutes ago
    source: 'network-policy',
    namespace: 'production',
    pod: 'web-app-xyz789',
    status: 'active',
    acknowledged: false,
  },
];

function SeverityChip({ severity }) {
  const getSeverityProps = (severity) => {
    switch (severity.toLowerCase()) {
      case 'critical':
        return { color: 'error', icon: <ErrorIcon /> };
      case 'error':
        return { color: 'error', icon: <ErrorIcon /> };
      case 'warning':
        return { color: 'warning', icon: <WarningIcon /> };
      case 'info':
        return { color: 'info', icon: <InfoIcon /> };
      default:
        return { color: 'default', icon: <InfoIcon /> };
    }
  };

  const { color, icon } = getSeverityProps(severity);
  
  return (
    <Chip
      label={severity}
      color={color}
      size="small"
      icon={icon}
      variant="outlined"
    />
  );
}

function StatusChip({ status }) {
  const getStatusProps = (status) => {
    switch (status.toLowerCase()) {
      case 'active':
        return { color: 'error', label: 'Active' };
      case 'resolved':
        return { color: 'success', label: 'Resolved' };
      case 'acknowledged':
        return { color: 'info', label: 'Acknowledged' };
      default:
        return { color: 'default', label: status };
    }
  };

  const { color, label } = getStatusProps(status);
  
  return (
    <Chip
      label={label}
      color={color}
      size="small"
      variant="outlined"
    />
  );
}

function Alerts() {
  const { state } = useApp();
  const [alerts, setAlerts] = useState([]);
  const [filteredAlerts, setFilteredAlerts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [selectedAlert, setSelectedAlert] = useState(null);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [lastUpdated, setLastUpdated] = useState(new Date());
  
  // Filter states
  const [severityFilter, setSeverityFilter] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [sourceFilter, setSourceFilter] = useState('');
  const [namespaceFilter, setNamespaceFilter] = useState('');

  useEffect(() => {
    loadAlerts();
    
    // Set up auto-refresh every 30 seconds
    const interval = setInterval(loadAlerts, 30000);
    
    return () => clearInterval(interval);
  }, []);

  useEffect(() => {
    applyFilters();
  }, [alerts, severityFilter, statusFilter, sourceFilter, namespaceFilter]);

  const loadAlerts = async () => {
    try {
      setLoading(true);
      setError(null);
      
      const alertsData = await apiService.getAlerts();
      setAlerts(alertsData);
      setLastUpdated(new Date());
    } catch (err) {
      console.error('Failed to load alerts:', err);
      setError(err.message);
      
      // Use sample data as fallback
      setAlerts(sampleAlerts);
    } finally {
      setLoading(false);
    }
  };

  const applyFilters = () => {
    let filtered = [...alerts];

    if (severityFilter) {
      filtered = filtered.filter(alert => alert.severity === severityFilter);
    }

    if (statusFilter) {
      filtered = filtered.filter(alert => alert.status === statusFilter);
    }

    if (sourceFilter) {
      filtered = filtered.filter(alert => alert.source === sourceFilter);
    }

    if (namespaceFilter) {
      filtered = filtered.filter(alert => alert.namespace === namespaceFilter);
    }

    setFilteredAlerts(filtered);
  };

  const handleRefresh = () => {
    loadAlerts();
  };

  const handleViewAlert = (alert) => {
    setSelectedAlert(alert);
    setDialogOpen(true);
  };

  const handleCloseDialog = () => {
    setDialogOpen(false);
    setSelectedAlert(null);
  };

  const handleAcknowledgeAlert = async (alertId) => {
    try {
      await apiService.acknowledgeAlert(alertId);
      
      // Update local state
      setAlerts(alerts.map(alert => 
        alert.id === alertId 
          ? { ...alert, acknowledged: true }
          : alert
      ));
    } catch (err) {
      console.error('Failed to acknowledge alert:', err);
      setError(err.message);
    }
  };

  const handleDeleteAlert = async (alertId) => {
    try {
      await apiService.deleteAlert(alertId);
      
      // Update local state
      setAlerts(alerts.filter(alert => alert.id !== alertId));
    } catch (err) {
      console.error('Failed to delete alert:', err);
      setError(err.message);
    }
  };

  const clearFilters = () => {
    setSeverityFilter('');
    setStatusFilter('');
    setSourceFilter('');
    setNamespaceFilter('');
  };

  const getAlertCounts = () => {
    const active = alerts.filter(a => a.status === 'active').length;
    const critical = alerts.filter(a => a.severity === 'critical').length;
    const unacknowledged = alerts.filter(a => !a.acknowledged).length;
    
    return { active, critical, unacknowledged, total: alerts.length };
  };

  const counts = getAlertCounts();

  if (loading && alerts.length === 0) {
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
          Security Alerts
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

      {/* Alert Summary Cards */}
      <Grid container spacing={3} sx={{ mb: 4 }}>
        <Grid item xs={12} sm={6} md={3}>
          <Card>
            <CardContent>
              <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <Box>
                  <Typography color="textSecondary" gutterBottom variant="overline">
                    Total Alerts
                  </Typography>
                  <Typography variant="h4" component="div" color="primary">
                    {counts.total}
                  </Typography>
                </Box>
                <NotificationsIcon sx={{ fontSize: 40, color: 'primary.main', opacity: 0.7 }} />
              </Box>
            </CardContent>
          </Card>
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <Card>
            <CardContent>
              <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <Box>
                  <Typography color="textSecondary" gutterBottom variant="overline">
                    Active Alerts
                  </Typography>
                  <Typography variant="h4" component="div" color="error.main">
                    {counts.active}
                  </Typography>
                </Box>
                <Badge badgeContent={counts.active} color="error">
                  <ErrorIcon sx={{ fontSize: 40, color: 'error.main', opacity: 0.7 }} />
                </Badge>
              </Box>
            </CardContent>
          </Card>
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <Card>
            <CardContent>
              <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <Box>
                  <Typography color="textSecondary" gutterBottom variant="overline">
                    Critical
                  </Typography>
                  <Typography variant="h4" component="div" color="error.main">
                    {counts.critical}
                  </Typography>
                </Box>
                <ErrorIcon sx={{ fontSize: 40, color: 'error.main', opacity: 0.7 }} />
              </Box>
            </CardContent>
          </Card>
        </Grid>
        <Grid item xs={12} sm={6} md={3}>
          <Card>
            <CardContent>
              <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <Box>
                  <Typography color="textSecondary" gutterBottom variant="overline">
                    Unacknowledged
                  </Typography>
                  <Typography variant="h4" component="div" color="warning.main">
                    {counts.unacknowledged}
                  </Typography>
                </Box>
                <WarningIcon sx={{ fontSize: 40, color: 'warning.main', opacity: 0.7 }} />
              </Box>
            </CardContent>
          </Card>
        </Grid>
      </Grid>

      {/* Filters */}
      <Card sx={{ mb: 3 }}>
        <CardContent>
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, mb: 2 }}>
            <FilterIcon />
            <Typography variant="h6">Filters</Typography>
            <Button
              size="small"
              startIcon={<ClearIcon />}
              onClick={clearFilters}
              disabled={!severityFilter && !statusFilter && !sourceFilter && !namespaceFilter}
            >
              Clear All
            </Button>
          </Box>
          <Grid container spacing={2}>
            <Grid item xs={12} sm={6} md={3}>
              <FormControl fullWidth size="small">
                <InputLabel>Severity</InputLabel>
                <Select
                  value={severityFilter}
                  label="Severity"
                  onChange={(e) => setSeverityFilter(e.target.value)}
                >
                  <MenuItem value="">All</MenuItem>
                  <MenuItem value="critical">Critical</MenuItem>
                  <MenuItem value="error">Error</MenuItem>
                  <MenuItem value="warning">Warning</MenuItem>
                  <MenuItem value="info">Info</MenuItem>
                </Select>
              </FormControl>
            </Grid>
            <Grid item xs={12} sm={6} md={3}>
              <FormControl fullWidth size="small">
                <InputLabel>Status</InputLabel>
                <Select
                  value={statusFilter}
                  label="Status"
                  onChange={(e) => setStatusFilter(e.target.value)}
                >
                  <MenuItem value="">All</MenuItem>
                  <MenuItem value="active">Active</MenuItem>
                  <MenuItem value="resolved">Resolved</MenuItem>
                </Select>
              </FormControl>
            </Grid>
            <Grid item xs={12} sm={6} md={3}>
              <FormControl fullWidth size="small">
                <InputLabel>Source</InputLabel>
                <Select
                  value={sourceFilter}
                  label="Source"
                  onChange={(e) => setSourceFilter(e.target.value)}
                >
                  <MenuItem value="">All</MenuItem>
                  <MenuItem value="monitoring">Monitoring</MenuItem>
                  <MenuItem value="security-scanner">Security Scanner</MenuItem>
                  <MenuItem value="kubernetes">Kubernetes</MenuItem>
                  <MenuItem value="network-policy">Network Policy</MenuItem>
                </Select>
              </FormControl>
            </Grid>
            <Grid item xs={12} sm={6} md={3}>
              <FormControl fullWidth size="small">
                <InputLabel>Namespace</InputLabel>
                <Select
                  value={namespaceFilter}
                  label="Namespace"
                  onChange={(e) => setNamespaceFilter(e.target.value)}
                >
                  <MenuItem value="">All</MenuItem>
                  <MenuItem value="default">default</MenuItem>
                  <MenuItem value="kube-system">kube-system</MenuItem>
                  <MenuItem value="production">production</MenuItem>
                  <MenuItem value="monitoring">monitoring</MenuItem>
                </Select>
              </FormControl>
            </Grid>
          </Grid>
        </CardContent>
      </Card>

      {/* Alerts Table */}
      <Card>
        <CardContent>
          <Typography variant="h6" gutterBottom>
            Alerts ({filteredAlerts.length})
          </Typography>
          <TableContainer>
            <Table>
              <TableHead>
                <TableRow>
                  <TableCell>Title</TableCell>
                  <TableCell>Severity</TableCell>
                  <TableCell>Status</TableCell>
                  <TableCell>Source</TableCell>
                  <TableCell>Namespace</TableCell>
                  <TableCell>Time</TableCell>
                  <TableCell align="center">Actions</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {filteredAlerts.map((alert) => (
                  <TableRow 
                    key={alert.id}
                    sx={{ 
                      backgroundColor: !alert.acknowledged ? 'action.hover' : 'inherit',
                      '&:hover': { backgroundColor: 'action.selected' }
                    }}
                  >
                    <TableCell component="th" scope="row">
                      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                        {!alert.acknowledged && (
                          <Box
                            sx={{
                              width: 8,
                              height: 8,
                              borderRadius: '50%',
                              backgroundColor: 'error.main',
                            }}
                          />
                        )}
                        <Typography variant="body2" fontWeight={!alert.acknowledged ? 'bold' : 'normal'}>
                          {alert.title}
                        </Typography>
                      </Box>
                    </TableCell>
                    <TableCell>
                      <SeverityChip severity={alert.severity} />
                    </TableCell>
                    <TableCell>
                      <StatusChip status={alert.status} />
                    </TableCell>
                    <TableCell>{alert.source}</TableCell>
                    <TableCell>{alert.namespace}</TableCell>
                    <TableCell>
                      {alert.timestamp.toLocaleString()}
                    </TableCell>
                    <TableCell align="center">
                      <Box sx={{ display: 'flex', gap: 1 }}>
                        <Tooltip title="View Details">
                          <IconButton
                            size="small"
                            onClick={() => handleViewAlert(alert)}
                          >
                            <ViewIcon />
                          </IconButton>
                        </Tooltip>
                        {!alert.acknowledged && (
                          <Tooltip title="Acknowledge">
                            <IconButton
                              size="small"
                              onClick={() => handleAcknowledgeAlert(alert.id)}
                            >
                              <MarkReadIcon />
                            </IconButton>
                          </Tooltip>
                        )}
                        <Tooltip title="Delete">
                          <IconButton
                            size="small"
                            onClick={() => handleDeleteAlert(alert.id)}
                            color="error"
                          >
                            <DeleteIcon />
                          </IconButton>
                        </Tooltip>
                      </Box>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        </CardContent>
      </Card>

      {/* Alert Details Dialog */}
      <Dialog open={dialogOpen} onClose={handleCloseDialog} maxWidth="md" fullWidth>
        <DialogTitle>
          Alert Details
        </DialogTitle>
        <DialogContent>
          {selectedAlert && (
            <Box>
              <Grid container spacing={2} sx={{ mb: 3 }}>
                <Grid item xs={12}>
                  <Typography variant="h6" gutterBottom>
                    {selectedAlert.title}
                  </Typography>
                  <Typography variant="body1" color="text.secondary" paragraph>
                    {selectedAlert.message}
                  </Typography>
                </Grid>
              </Grid>
              
              <Grid container spacing={2} sx={{ mb: 3 }}>
                <Grid item xs={6} sm={3}>
                  <Typography variant="body2" color="text.secondary">
                    Severity
                  </Typography>
                  <SeverityChip severity={selectedAlert.severity} />
                </Grid>
                <Grid item xs={6} sm={3}>
                  <Typography variant="body2" color="text.secondary">
                    Status
                  </Typography>
                  <StatusChip status={selectedAlert.status} />
                </Grid>
                <Grid item xs={6} sm={3}>
                  <Typography variant="body2" color="text.secondary">
                    Source
                  </Typography>
                  <Typography variant="body1">
                    {selectedAlert.source}
                  </Typography>
                </Grid>
                <Grid item xs={6} sm={3}>
                  <Typography variant="body2" color="text.secondary">
                    Namespace
                  </Typography>
                  <Typography variant="body1">
                    {selectedAlert.namespace}
                  </Typography>
                </Grid>
              </Grid>

              <Grid container spacing={2} sx={{ mb: 3 }}>
                <Grid item xs={6}>
                  <Typography variant="body2" color="text.secondary">
                    Timestamp
                  </Typography>
                  <Typography variant="body1">
                    {selectedAlert.timestamp.toLocaleString()}
                  </Typography>
                </Grid>
                <Grid item xs={6}>
                  <Typography variant="body2" color="text.secondary">
                    Pod
                  </Typography>
                  <Typography variant="body1">
                    {selectedAlert.pod || 'N/A'}
                  </Typography>
                </Grid>
              </Grid>

              <Divider sx={{ my: 2 }} />
              
              <Typography variant="h6" gutterBottom>
                Recommended Actions
              </Typography>
              <List dense>
                <ListItem>
                  <ListItemIcon>
                    <CheckIcon color="primary" />
                  </ListItemIcon>
                  <ListItemText primary="Investigate the root cause of the alert" />
                </ListItem>
                <ListItem>
                  <ListItemIcon>
                    <CheckIcon color="primary" />
                  </ListItemIcon>
                  <ListItemText primary="Check related logs and metrics" />
                </ListItem>
                <ListItem>
                  <ListItemIcon>
                    <CheckIcon color="primary" />
                  </ListItemIcon>
                  <ListItemText primary="Apply necessary fixes or patches" />
                </ListItem>
                <ListItem>
                  <ListItemIcon>
                    <CheckIcon color="primary" />
                  </ListItemIcon>
                  <ListItemText primary="Monitor for similar issues" />
                </ListItem>
              </List>
            </Box>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={handleCloseDialog}>Close</Button>
          {selectedAlert && !selectedAlert.acknowledged && (
            <Button 
              variant="contained" 
              onClick={() => {
                handleAcknowledgeAlert(selectedAlert.id);
                handleCloseDialog();
              }}
            >
              Acknowledge
            </Button>
          )}
        </DialogActions>
      </Dialog>
    </Box>
  );
}

export default Alerts;