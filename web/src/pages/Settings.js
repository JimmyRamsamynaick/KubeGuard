import React, { useState, useEffect } from 'react';
import {
  Box,
  Grid,
  Card,
  CardContent,
  Typography,
  TextField,
  Button,
  Switch,
  FormControlLabel,
  FormControl,
  InputLabel,
  Select,
  MenuItem,
  Divider,
  Alert,
  Snackbar,
  List,
  ListItem,
  ListItemText,
  ListItemSecondaryAction,
  IconButton,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Chip,
  Tab,
  Tabs,
  Paper,
} from '@mui/material';
import {
  Save as SaveIcon,
  Refresh as RefreshIcon,
  Delete as DeleteIcon,
  Add as AddIcon,
  Edit as EditIcon,
  Notifications as NotificationsIcon,
  Security as SecurityIcon,
  Settings as SettingsIcon,
  Storage as StorageIcon,
} from '@mui/icons-material';

import { useApp } from '../context/AppContext';
import { apiService } from '../services/apiService';

function TabPanel({ children, value, index, ...other }) {
  return (
    <div
      role="tabpanel"
      hidden={value !== index}
      id={`settings-tabpanel-${index}`}
      aria-labelledby={`settings-tab-${index}`}
      {...other}
    >
      {value === index && (
        <Box sx={{ p: 3 }}>
          {children}
        </Box>
      )}
    </div>
  );
}

function Settings() {
  const { state } = useApp();
  const [tabValue, setTabValue] = useState(0);
  const [settings, setSettings] = useState({
    general: {
      refreshInterval: 30,
      theme: 'light',
      language: 'en',
      timezone: 'UTC',
    },
    notifications: {
      emailEnabled: true,
      slackEnabled: false,
      webhookEnabled: false,
      criticalAlerts: true,
      warningAlerts: true,
      infoAlerts: false,
      emailAddress: 'admin@example.com',
      slackWebhook: '',
      customWebhook: '',
    },
    security: {
      scanInterval: 60,
      autoScan: true,
      scanOnDeploy: true,
      retentionDays: 30,
      severityThreshold: 'medium',
      excludeNamespaces: ['kube-system', 'kube-public'],
    },
    storage: {
      dataRetention: 90,
      logLevel: 'info',
      maxLogSize: 100,
      backupEnabled: true,
      backupInterval: 24,
    },
  });
  
  const [loading, setLoading] = useState(false);
  const [snackbar, setSnackbar] = useState({ open: false, message: '', severity: 'success' });
  const [dialogOpen, setDialogOpen] = useState(false);
  const [newNamespace, setNewNamespace] = useState('');

  useEffect(() => {
    loadSettings();
  }, []);

  const loadSettings = async () => {
    try {
      setLoading(true);
      const settingsData = await apiService.getSettings();
      setSettings(settingsData);
    } catch (err) {
      console.error('Failed to load settings:', err);
      showSnackbar('Failed to load settings. Using defaults.', 'warning');
    } finally {
      setLoading(false);
    }
  };

  const saveSettings = async () => {
    try {
      setLoading(true);
      await apiService.updateSettings(settings);
      showSnackbar('Settings saved successfully!', 'success');
    } catch (err) {
      console.error('Failed to save settings:', err);
      showSnackbar('Failed to save settings. Please try again.', 'error');
    } finally {
      setLoading(false);
    }
  };

  const showSnackbar = (message, severity) => {
    setSnackbar({ open: true, message, severity });
  };

  const handleCloseSnackbar = () => {
    setSnackbar({ ...snackbar, open: false });
  };

  const handleTabChange = (event, newValue) => {
    setTabValue(newValue);
  };

  const handleSettingChange = (category, key, value) => {
    setSettings(prev => ({
      ...prev,
      [category]: {
        ...prev[category],
        [key]: value,
      },
    }));
  };

  const handleAddNamespace = () => {
    if (newNamespace && !settings.security.excludeNamespaces.includes(newNamespace)) {
      handleSettingChange('security', 'excludeNamespaces', [
        ...settings.security.excludeNamespaces,
        newNamespace,
      ]);
      setNewNamespace('');
      setDialogOpen(false);
    }
  };

  const handleRemoveNamespace = (namespace) => {
    handleSettingChange('security', 'excludeNamespaces', 
      settings.security.excludeNamespaces.filter(ns => ns !== namespace)
    );
  };

  const testConnection = async (type) => {
    try {
      setLoading(true);
      await apiService.testNotification(type, settings.notifications);
      showSnackbar(`${type} connection test successful!`, 'success');
    } catch (err) {
      console.error(`Failed to test ${type} connection:`, err);
      showSnackbar(`${type} connection test failed. Please check your settings.`, 'error');
    } finally {
      setLoading(false);
    }
  };

  return (
    <Box sx={{ flexGrow: 1 }}>
      {/* Header */}
      <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', mb: 3 }}>
        <Typography variant="h4" component="h1" fontWeight="bold">
          Settings
        </Typography>
        <Button
          variant="contained"
          startIcon={<SaveIcon />}
          onClick={saveSettings}
          disabled={loading}
        >
          Save Settings
        </Button>
      </Box>

      {/* Tabs */}
      <Paper sx={{ mb: 3 }}>
        <Tabs value={tabValue} onChange={handleTabChange} aria-label="settings tabs">
          <Tab icon={<SettingsIcon />} label="General" />
          <Tab icon={<NotificationsIcon />} label="Notifications" />
          <Tab icon={<SecurityIcon />} label="Security" />
          <Tab icon={<StorageIcon />} label="Storage" />
        </Tabs>
      </Paper>

      {/* General Settings */}
      <TabPanel value={tabValue} index={0}>
        <Grid container spacing={3}>
          <Grid item xs={12} md={6}>
            <Card>
              <CardContent>
                <Typography variant="h6" gutterBottom>
                  Application Settings
                </Typography>
                <Grid container spacing={2}>
                  <Grid item xs={12}>
                    <TextField
                      fullWidth
                      label="Refresh Interval (seconds)"
                      type="number"
                      value={settings.general.refreshInterval}
                      onChange={(e) => handleSettingChange('general', 'refreshInterval', parseInt(e.target.value))}
                      helperText="How often to refresh dashboard data"
                    />
                  </Grid>
                  <Grid item xs={12}>
                    <FormControl fullWidth>
                      <InputLabel>Theme</InputLabel>
                      <Select
                        value={settings.general.theme}
                        label="Theme"
                        onChange={(e) => handleSettingChange('general', 'theme', e.target.value)}
                      >
                        <MenuItem value="light">Light</MenuItem>
                        <MenuItem value="dark">Dark</MenuItem>
                        <MenuItem value="auto">Auto</MenuItem>
                      </Select>
                    </FormControl>
                  </Grid>
                  <Grid item xs={12}>
                    <FormControl fullWidth>
                      <InputLabel>Language</InputLabel>
                      <Select
                        value={settings.general.language}
                        label="Language"
                        onChange={(e) => handleSettingChange('general', 'language', e.target.value)}
                      >
                        <MenuItem value="en">English</MenuItem>
                        <MenuItem value="fr">Français</MenuItem>
                        <MenuItem value="es">Español</MenuItem>
                        <MenuItem value="de">Deutsch</MenuItem>
                      </Select>
                    </FormControl>
                  </Grid>
                  <Grid item xs={12}>
                    <FormControl fullWidth>
                      <InputLabel>Timezone</InputLabel>
                      <Select
                        value={settings.general.timezone}
                        label="Timezone"
                        onChange={(e) => handleSettingChange('general', 'timezone', e.target.value)}
                      >
                        <MenuItem value="UTC">UTC</MenuItem>
                        <MenuItem value="America/New_York">Eastern Time</MenuItem>
                        <MenuItem value="America/Los_Angeles">Pacific Time</MenuItem>
                        <MenuItem value="Europe/London">London</MenuItem>
                        <MenuItem value="Europe/Paris">Paris</MenuItem>
                        <MenuItem value="Asia/Tokyo">Tokyo</MenuItem>
                      </Select>
                    </FormControl>
                  </Grid>
                </Grid>
              </CardContent>
            </Card>
          </Grid>
        </Grid>
      </TabPanel>

      {/* Notifications Settings */}
      <TabPanel value={tabValue} index={1}>
        <Grid container spacing={3}>
          <Grid item xs={12} md={6}>
            <Card>
              <CardContent>
                <Typography variant="h6" gutterBottom>
                  Notification Channels
                </Typography>
                <List>
                  <ListItem>
                    <ListItemText primary="Email Notifications" />
                    <ListItemSecondaryAction>
                      <Switch
                        checked={settings.notifications.emailEnabled}
                        onChange={(e) => handleSettingChange('notifications', 'emailEnabled', e.target.checked)}
                      />
                    </ListItemSecondaryAction>
                  </ListItem>
                  <ListItem>
                    <ListItemText primary="Slack Notifications" />
                    <ListItemSecondaryAction>
                      <Switch
                        checked={settings.notifications.slackEnabled}
                        onChange={(e) => handleSettingChange('notifications', 'slackEnabled', e.target.checked)}
                      />
                    </ListItemSecondaryAction>
                  </ListItem>
                  <ListItem>
                    <ListItemText primary="Webhook Notifications" />
                    <ListItemSecondaryAction>
                      <Switch
                        checked={settings.notifications.webhookEnabled}
                        onChange={(e) => handleSettingChange('notifications', 'webhookEnabled', e.target.checked)}
                      />
                    </ListItemSecondaryAction>
                  </ListItem>
                </List>
                
                <Divider sx={{ my: 2 }} />
                
                <Typography variant="h6" gutterBottom>
                  Alert Types
                </Typography>
                <FormControlLabel
                  control={
                    <Switch
                      checked={settings.notifications.criticalAlerts}
                      onChange={(e) => handleSettingChange('notifications', 'criticalAlerts', e.target.checked)}
                    />
                  }
                  label="Critical Alerts"
                />
                <FormControlLabel
                  control={
                    <Switch
                      checked={settings.notifications.warningAlerts}
                      onChange={(e) => handleSettingChange('notifications', 'warningAlerts', e.target.checked)}
                    />
                  }
                  label="Warning Alerts"
                />
                <FormControlLabel
                  control={
                    <Switch
                      checked={settings.notifications.infoAlerts}
                      onChange={(e) => handleSettingChange('notifications', 'infoAlerts', e.target.checked)}
                    />
                  }
                  label="Info Alerts"
                />
              </CardContent>
            </Card>
          </Grid>
          
          <Grid item xs={12} md={6}>
            <Card>
              <CardContent>
                <Typography variant="h6" gutterBottom>
                  Configuration
                </Typography>
                <Grid container spacing={2}>
                  <Grid item xs={12}>
                    <TextField
                      fullWidth
                      label="Email Address"
                      value={settings.notifications.emailAddress}
                      onChange={(e) => handleSettingChange('notifications', 'emailAddress', e.target.value)}
                      disabled={!settings.notifications.emailEnabled}
                    />
                    {settings.notifications.emailEnabled && (
                      <Button
                        size="small"
                        onClick={() => testConnection('email')}
                        sx={{ mt: 1 }}
                      >
                        Test Email
                      </Button>
                    )}
                  </Grid>
                  <Grid item xs={12}>
                    <TextField
                      fullWidth
                      label="Slack Webhook URL"
                      value={settings.notifications.slackWebhook}
                      onChange={(e) => handleSettingChange('notifications', 'slackWebhook', e.target.value)}
                      disabled={!settings.notifications.slackEnabled}
                    />
                    {settings.notifications.slackEnabled && (
                      <Button
                        size="small"
                        onClick={() => testConnection('slack')}
                        sx={{ mt: 1 }}
                      >
                        Test Slack
                      </Button>
                    )}
                  </Grid>
                  <Grid item xs={12}>
                    <TextField
                      fullWidth
                      label="Custom Webhook URL"
                      value={settings.notifications.customWebhook}
                      onChange={(e) => handleSettingChange('notifications', 'customWebhook', e.target.value)}
                      disabled={!settings.notifications.webhookEnabled}
                    />
                    {settings.notifications.webhookEnabled && (
                      <Button
                        size="small"
                        onClick={() => testConnection('webhook')}
                        sx={{ mt: 1 }}
                      >
                        Test Webhook
                      </Button>
                    )}
                  </Grid>
                </Grid>
              </CardContent>
            </Card>
          </Grid>
        </Grid>
      </TabPanel>

      {/* Security Settings */}
      <TabPanel value={tabValue} index={2}>
        <Grid container spacing={3}>
          <Grid item xs={12} md={6}>
            <Card>
              <CardContent>
                <Typography variant="h6" gutterBottom>
                  Scan Configuration
                </Typography>
                <Grid container spacing={2}>
                  <Grid item xs={12}>
                    <TextField
                      fullWidth
                      label="Scan Interval (minutes)"
                      type="number"
                      value={settings.security.scanInterval}
                      onChange={(e) => handleSettingChange('security', 'scanInterval', parseInt(e.target.value))}
                      helperText="How often to run automatic security scans"
                    />
                  </Grid>
                  <Grid item xs={12}>
                    <FormControlLabel
                      control={
                        <Switch
                          checked={settings.security.autoScan}
                          onChange={(e) => handleSettingChange('security', 'autoScan', e.target.checked)}
                        />
                      }
                      label="Enable Automatic Scanning"
                    />
                  </Grid>
                  <Grid item xs={12}>
                    <FormControlLabel
                      control={
                        <Switch
                          checked={settings.security.scanOnDeploy}
                          onChange={(e) => handleSettingChange('security', 'scanOnDeploy', e.target.checked)}
                        />
                      }
                      label="Scan on New Deployments"
                    />
                  </Grid>
                  <Grid item xs={12}>
                    <TextField
                      fullWidth
                      label="Data Retention (days)"
                      type="number"
                      value={settings.security.retentionDays}
                      onChange={(e) => handleSettingChange('security', 'retentionDays', parseInt(e.target.value))}
                      helperText="How long to keep scan results"
                    />
                  </Grid>
                  <Grid item xs={12}>
                    <FormControl fullWidth>
                      <InputLabel>Severity Threshold</InputLabel>
                      <Select
                        value={settings.security.severityThreshold}
                        label="Severity Threshold"
                        onChange={(e) => handleSettingChange('security', 'severityThreshold', e.target.value)}
                      >
                        <MenuItem value="low">Low</MenuItem>
                        <MenuItem value="medium">Medium</MenuItem>
                        <MenuItem value="high">High</MenuItem>
                        <MenuItem value="critical">Critical</MenuItem>
                      </Select>
                    </FormControl>
                  </Grid>
                </Grid>
              </CardContent>
            </Card>
          </Grid>
          
          <Grid item xs={12} md={6}>
            <Card>
              <CardContent>
                <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', mb: 2 }}>
                  <Typography variant="h6">
                    Excluded Namespaces
                  </Typography>
                  <Button
                    size="small"
                    startIcon={<AddIcon />}
                    onClick={() => setDialogOpen(true)}
                  >
                    Add
                  </Button>
                </Box>
                <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 1 }}>
                  {settings.security.excludeNamespaces.map((namespace) => (
                    <Chip
                      key={namespace}
                      label={namespace}
                      onDelete={() => handleRemoveNamespace(namespace)}
                      color="primary"
                      variant="outlined"
                    />
                  ))}
                </Box>
              </CardContent>
            </Card>
          </Grid>
        </Grid>
      </TabPanel>

      {/* Storage Settings */}
      <TabPanel value={tabValue} index={3}>
        <Grid container spacing={3}>
          <Grid item xs={12} md={6}>
            <Card>
              <CardContent>
                <Typography variant="h6" gutterBottom>
                  Data Management
                </Typography>
                <Grid container spacing={2}>
                  <Grid item xs={12}>
                    <TextField
                      fullWidth
                      label="Data Retention (days)"
                      type="number"
                      value={settings.storage.dataRetention}
                      onChange={(e) => handleSettingChange('storage', 'dataRetention', parseInt(e.target.value))}
                      helperText="How long to keep application data"
                    />
                  </Grid>
                  <Grid item xs={12}>
                    <FormControl fullWidth>
                      <InputLabel>Log Level</InputLabel>
                      <Select
                        value={settings.storage.logLevel}
                        label="Log Level"
                        onChange={(e) => handleSettingChange('storage', 'logLevel', e.target.value)}
                      >
                        <MenuItem value="debug">Debug</MenuItem>
                        <MenuItem value="info">Info</MenuItem>
                        <MenuItem value="warn">Warning</MenuItem>
                        <MenuItem value="error">Error</MenuItem>
                      </Select>
                    </FormControl>
                  </Grid>
                  <Grid item xs={12}>
                    <TextField
                      fullWidth
                      label="Max Log Size (MB)"
                      type="number"
                      value={settings.storage.maxLogSize}
                      onChange={(e) => handleSettingChange('storage', 'maxLogSize', parseInt(e.target.value))}
                      helperText="Maximum size for log files"
                    />
                  </Grid>
                </Grid>
              </CardContent>
            </Card>
          </Grid>
          
          <Grid item xs={12} md={6}>
            <Card>
              <CardContent>
                <Typography variant="h6" gutterBottom>
                  Backup Configuration
                </Typography>
                <Grid container spacing={2}>
                  <Grid item xs={12}>
                    <FormControlLabel
                      control={
                        <Switch
                          checked={settings.storage.backupEnabled}
                          onChange={(e) => handleSettingChange('storage', 'backupEnabled', e.target.checked)}
                        />
                      }
                      label="Enable Automatic Backups"
                    />
                  </Grid>
                  <Grid item xs={12}>
                    <TextField
                      fullWidth
                      label="Backup Interval (hours)"
                      type="number"
                      value={settings.storage.backupInterval}
                      onChange={(e) => handleSettingChange('storage', 'backupInterval', parseInt(e.target.value))}
                      disabled={!settings.storage.backupEnabled}
                      helperText="How often to create backups"
                    />
                  </Grid>
                </Grid>
              </CardContent>
            </Card>
          </Grid>
        </Grid>
      </TabPanel>

      {/* Add Namespace Dialog */}
      <Dialog open={dialogOpen} onClose={() => setDialogOpen(false)}>
        <DialogTitle>Add Excluded Namespace</DialogTitle>
        <DialogContent>
          <TextField
            autoFocus
            margin="dense"
            label="Namespace"
            fullWidth
            variant="outlined"
            value={newNamespace}
            onChange={(e) => setNewNamespace(e.target.value)}
            helperText="Enter the namespace to exclude from security scans"
          />
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setDialogOpen(false)}>Cancel</Button>
          <Button onClick={handleAddNamespace} variant="contained">Add</Button>
        </DialogActions>
      </Dialog>

      {/* Snackbar */}
      <Snackbar
        open={snackbar.open}
        autoHideDuration={6000}
        onClose={handleCloseSnackbar}
      >
        <Alert onClose={handleCloseSnackbar} severity={snackbar.severity}>
          {snackbar.message}
        </Alert>
      </Snackbar>
    </Box>
  );
}

export default Settings;