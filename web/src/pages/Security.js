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
  List,
  ListItem,
  ListItemText,
  Divider,
} from '@mui/material';
import {
  Refresh as RefreshIcon,
  Security as SecurityIcon,
  Warning as WarningIcon,
  Error as ErrorIcon,
  CheckCircle as CheckIcon,
  PlayArrow as ScanIcon,
  Visibility as ViewIcon,
  GetApp as DownloadIcon,
} from '@mui/icons-material';

import { useApp } from '../context/AppContext';
import { apiService } from '../services/apiService';

// Sample data for demonstration
const sampleScans = [
  {
    id: 1,
    timestamp: new Date(Date.now() - 3600000),
    namespace: 'default',
    status: 'completed',
    vulnerabilities: 5,
    criticalCount: 1,
    highCount: 2,
    mediumCount: 2,
    lowCount: 0,
  },
  {
    id: 2,
    timestamp: new Date(Date.now() - 7200000),
    namespace: 'kube-system',
    status: 'completed',
    vulnerabilities: 2,
    criticalCount: 0,
    highCount: 1,
    mediumCount: 1,
    lowCount: 0,
  },
  {
    id: 3,
    timestamp: new Date(Date.now() - 10800000),
    namespace: 'monitoring',
    status: 'running',
    vulnerabilities: 0,
    criticalCount: 0,
    highCount: 0,
    mediumCount: 0,
    lowCount: 0,
  },
];

const sampleVulnerabilities = [
  {
    id: 1,
    cve: 'CVE-2023-1234',
    severity: 'critical',
    title: 'Remote Code Execution in nginx',
    description: 'A critical vulnerability allowing remote code execution',
    pod: 'nginx-deployment-abc123',
    namespace: 'default',
    image: 'nginx:1.20',
    fixAvailable: true,
  },
  {
    id: 2,
    cve: 'CVE-2023-5678',
    severity: 'high',
    title: 'Privilege Escalation in Alpine',
    description: 'Local privilege escalation vulnerability',
    pod: 'app-pod-def456',
    namespace: 'default',
    image: 'alpine:3.14',
    fixAvailable: true,
  },
  {
    id: 3,
    cve: 'CVE-2023-9012',
    severity: 'medium',
    title: 'Information Disclosure',
    description: 'Sensitive information disclosure vulnerability',
    pod: 'redis-pod-ghi789',
    namespace: 'default',
    image: 'redis:6.2',
    fixAvailable: false,
  },
];

function SeverityChip({ severity, count }) {
  const getSeverityColor = (severity) => {
    switch (severity.toLowerCase()) {
      case 'critical':
        return 'error';
      case 'high':
        return 'warning';
      case 'medium':
        return 'info';
      case 'low':
        return 'success';
      default:
        return 'default';
    }
  };

  return (
    <Chip
      label={`${severity}: ${count}`}
      color={getSeverityColor(severity)}
      size="small"
      variant="outlined"
    />
  );
}

function StatusChip({ status }) {
  const getStatusProps = (status) => {
    switch (status.toLowerCase()) {
      case 'completed':
        return { color: 'success', icon: <CheckIcon /> };
      case 'running':
        return { color: 'info', icon: <CircularProgress size={16} /> };
      case 'failed':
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

function Security() {
  const { state } = useApp();
  const [scans, setScans] = useState([]);
  const [vulnerabilities, setVulnerabilities] = useState([]);
  const [loading, setLoading] = useState(true);
  const [scanning, setScanning] = useState(false);
  const [error, setError] = useState(null);
  const [selectedScan, setSelectedScan] = useState(null);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [lastUpdated, setLastUpdated] = useState(new Date());

  useEffect(() => {
    loadSecurityData();
    
    // Set up auto-refresh every 30 seconds
    const interval = setInterval(loadSecurityData, 30000);
    
    return () => clearInterval(interval);
  }, []);

  const loadSecurityData = async () => {
    try {
      setLoading(true);
      setError(null);
      
      // Load security scans and vulnerabilities
      const [scansData, vulnerabilitiesData] = await Promise.all([
        apiService.getSecurityScans(),
        apiService.getVulnerabilities(),
      ]);
      
      setScans(scansData);
      setVulnerabilities(vulnerabilitiesData);
      setLastUpdated(new Date());
    } catch (err) {
      console.error('Failed to load security data:', err);
      setError(err.message);
      
      // Use sample data as fallback
      setScans(sampleScans);
      setVulnerabilities(sampleVulnerabilities);
    } finally {
      setLoading(false);
    }
  };

  const handleRefresh = () => {
    loadSecurityData();
  };

  const handleTriggerScan = async (namespace = '') => {
    try {
      setScanning(true);
      await apiService.triggerSecurityScan(namespace);
      
      // Refresh data after a short delay
      setTimeout(() => {
        loadSecurityData();
        setScanning(false);
      }, 2000);
    } catch (err) {
      console.error('Failed to trigger scan:', err);
      setScanning(false);
      setError(err.message);
    }
  };

  const handleViewScan = (scan) => {
    setSelectedScan(scan);
    setDialogOpen(true);
  };

  const handleCloseDialog = () => {
    setDialogOpen(false);
    setSelectedScan(null);
  };

  const totalVulnerabilities = vulnerabilities.length;
  const criticalVulns = vulnerabilities.filter(v => v.severity === 'critical').length;
  const highVulns = vulnerabilities.filter(v => v.severity === 'high').length;
  const mediumVulns = vulnerabilities.filter(v => v.severity === 'medium').length;
  const lowVulns = vulnerabilities.filter(v => v.severity === 'low').length;

  if (loading && scans.length === 0) {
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
          Security Center
        </Typography>
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 2 }}>
          <Typography variant="body2" color="text.secondary">
            Last updated: {lastUpdated.toLocaleTimeString()}
          </Typography>
          <Button
            variant="contained"
            startIcon={<ScanIcon />}
            onClick={() => handleTriggerScan()}
            disabled={scanning}
            color="primary"
          >
            {scanning ? 'Scanning...' : 'Start Scan'}
          </Button>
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

      {/* Security Overview Cards */}
      <Grid container spacing={3} sx={{ mb: 4 }}>
        <Grid item xs={12} sm={6} md={3}>
          <Card>
            <CardContent>
              <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <Box>
                  <Typography color="textSecondary" gutterBottom variant="overline">
                    Total Vulnerabilities
                  </Typography>
                  <Typography variant="h4" component="div" color="primary">
                    {totalVulnerabilities}
                  </Typography>
                </Box>
                <SecurityIcon sx={{ fontSize: 40, color: 'primary.main', opacity: 0.7 }} />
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
                    {criticalVulns}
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
                    High Risk
                  </Typography>
                  <Typography variant="h4" component="div" color="warning.main">
                    {highVulns}
                  </Typography>
                </Box>
                <WarningIcon sx={{ fontSize: 40, color: 'warning.main', opacity: 0.7 }} />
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
                    Scans Today
                  </Typography>
                  <Typography variant="h4" component="div" color="info.main">
                    {scans.length}
                  </Typography>
                </Box>
                <ScanIcon sx={{ fontSize: 40, color: 'info.main', opacity: 0.7 }} />
              </Box>
            </CardContent>
          </Card>
        </Grid>
      </Grid>

      {/* Tables Row */}
      <Grid container spacing={3}>
        {/* Recent Scans */}
        <Grid item xs={12} lg={6}>
          <Card>
            <CardContent>
              <Typography variant="h6" gutterBottom>
                Recent Security Scans
              </Typography>
              <TableContainer>
                <Table size="small">
                  <TableHead>
                    <TableRow>
                      <TableCell>Namespace</TableCell>
                      <TableCell>Time</TableCell>
                      <TableCell align="center">Status</TableCell>
                      <TableCell align="right">Vulnerabilities</TableCell>
                      <TableCell align="center">Actions</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {scans.map((scan) => (
                      <TableRow key={scan.id}>
                        <TableCell component="th" scope="row">
                          {scan.namespace}
                        </TableCell>
                        <TableCell>
                          {scan.timestamp.toLocaleTimeString()}
                        </TableCell>
                        <TableCell align="center">
                          <StatusChip status={scan.status} />
                        </TableCell>
                        <TableCell align="right">
                          {scan.vulnerabilities}
                        </TableCell>
                        <TableCell align="center">
                          <Tooltip title="View Details">
                            <IconButton
                              size="small"
                              onClick={() => handleViewScan(scan)}
                              disabled={scan.status === 'running'}
                            >
                              <ViewIcon />
                            </IconButton>
                          </Tooltip>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </TableContainer>
            </CardContent>
          </Card>
        </Grid>

        {/* Vulnerabilities */}
        <Grid item xs={12} lg={6}>
          <Card>
            <CardContent>
              <Typography variant="h6" gutterBottom>
                Active Vulnerabilities
              </Typography>
              <TableContainer>
                <Table size="small">
                  <TableHead>
                    <TableRow>
                      <TableCell>CVE</TableCell>
                      <TableCell>Severity</TableCell>
                      <TableCell>Pod</TableCell>
                      <TableCell align="center">Fix Available</TableCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {vulnerabilities.slice(0, 5).map((vuln) => (
                      <TableRow key={vuln.id}>
                        <TableCell component="th" scope="row">
                          {vuln.cve}
                        </TableCell>
                        <TableCell>
                          <SeverityChip severity={vuln.severity} count={1} />
                        </TableCell>
                        <TableCell>{vuln.pod}</TableCell>
                        <TableCell align="center">
                          {vuln.fixAvailable ? (
                            <CheckIcon color="success" />
                          ) : (
                            <ErrorIcon color="error" />
                          )}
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

      {/* Scan Details Dialog */}
      <Dialog open={dialogOpen} onClose={handleCloseDialog} maxWidth="md" fullWidth>
        <DialogTitle>
          Scan Details - {selectedScan?.namespace}
        </DialogTitle>
        <DialogContent>
          {selectedScan && (
            <Box>
              <Grid container spacing={2} sx={{ mb: 3 }}>
                <Grid item xs={6}>
                  <Typography variant="body2" color="text.secondary">
                    Scan Time
                  </Typography>
                  <Typography variant="body1">
                    {selectedScan.timestamp.toLocaleString()}
                  </Typography>
                </Grid>
                <Grid item xs={6}>
                  <Typography variant="body2" color="text.secondary">
                    Status
                  </Typography>
                  <StatusChip status={selectedScan.status} />
                </Grid>
              </Grid>
              
              <Typography variant="h6" gutterBottom>
                Vulnerability Summary
              </Typography>
              <Box sx={{ display: 'flex', gap: 1, mb: 3, flexWrap: 'wrap' }}>
                <SeverityChip severity="Critical" count={selectedScan.criticalCount} />
                <SeverityChip severity="High" count={selectedScan.highCount} />
                <SeverityChip severity="Medium" count={selectedScan.mediumCount} />
                <SeverityChip severity="Low" count={selectedScan.lowCount} />
              </Box>
              
              <Typography variant="h6" gutterBottom>
                Recommendations
              </Typography>
              <List dense>
                <ListItem>
                  <ListItemText primary="Update container images to latest versions" />
                </ListItem>
                <ListItem>
                  <ListItemText primary="Review and apply security patches" />
                </ListItem>
                <ListItem>
                  <ListItemText primary="Implement network policies" />
                </ListItem>
                <ListItem>
                  <ListItemText primary="Enable pod security standards" />
                </ListItem>
              </List>
            </Box>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={handleCloseDialog}>Close</Button>
          <Button variant="contained" startIcon={<DownloadIcon />}>
            Export Report
          </Button>
        </DialogActions>
      </Dialog>
    </Box>
  );
}

export default Security;