import React, { useState, useEffect } from 'react';
import { Routes, Route, Navigate } from 'react-router-dom';
import { Box, CssBaseline, Toolbar } from '@mui/material';
import { ThemeProvider, createTheme } from '@mui/material/styles';

// Components
import Sidebar from './components/Layout/Sidebar';
import TopBar from './components/Layout/TopBar';
import Dashboard from './pages/Dashboard';
import Clusters from './pages/Clusters';
import Security from './pages/Security';
import Alerts from './pages/Alerts';
import Settings from './pages/Settings';

// Services
import { websocketService } from './services/websocketService';
import { apiService } from './services/apiService';

// Context
import { AppProvider } from './context/AppContext';

const theme = createTheme({
  palette: {
    mode: 'light',
    primary: {
      main: '#1976d2',
    },
    secondary: {
      main: '#dc004e',
    },
    background: {
      default: '#f5f5f5',
    },
  },
});

const drawerWidth = 240;

function App() {
  const [mobileOpen, setMobileOpen] = useState(false);
  const [isConnected, setIsConnected] = useState(false);
  const [clusterInfo, setClusterInfo] = useState(null);

  useEffect(() => {
    // Initialize WebSocket connection
    websocketService.connect();
    
    websocketService.on('connect', () => {
      setIsConnected(true);
      console.log('Connected to KubeGuard WebSocket');
    });

    websocketService.on('disconnect', () => {
      setIsConnected(false);
      console.log('Disconnected from KubeGuard WebSocket');
    });

    // Load initial cluster information
    loadClusterInfo();

    return () => {
      websocketService.disconnect();
    };
  }, []);

  const loadClusterInfo = async () => {
    try {
      const info = await apiService.getClusterInfo();
      setClusterInfo(info);
    } catch (error) {
      console.error('Failed to load cluster info:', error);
    }
  };

  const handleDrawerToggle = () => {
    setMobileOpen(!mobileOpen);
  };

  return (
    <AppProvider>
      <ThemeProvider theme={theme}>
        <Box sx={{ display: 'flex' }}>
          <CssBaseline />
          
          <TopBar 
            drawerWidth={drawerWidth}
            handleDrawerToggle={handleDrawerToggle}
            isConnected={isConnected}
            clusterInfo={clusterInfo}
          />
          
          <Sidebar 
            drawerWidth={drawerWidth}
            mobileOpen={mobileOpen}
            handleDrawerToggle={handleDrawerToggle}
          />
          
          <Box
            component="main"
            sx={{
              flexGrow: 1,
              p: 3,
              width: { sm: `calc(100% - ${drawerWidth}px)` },
              minHeight: '100vh',
              backgroundColor: 'background.default',
            }}
          >
            <Toolbar />
            
            <Routes>
              <Route path="/" element={<Navigate to="/dashboard" replace />} />
              <Route path="/dashboard" element={<Dashboard />} />
              <Route path="/clusters" element={<Clusters />} />
              <Route path="/security" element={<Security />} />
              <Route path="/alerts" element={<Alerts />} />
              <Route path="/settings" element={<Settings />} />
            </Routes>
          </Box>
        </Box>
      </ThemeProvider>
    </AppProvider>
  );
}

export default App;