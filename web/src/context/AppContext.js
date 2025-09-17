import React, { createContext, useContext, useReducer, useEffect } from 'react';
import { websocketService } from '../services/websocketService';

// Initial state
const initialState = {
  clusters: [],
  alerts: [],
  metrics: {
    totalPods: 0,
    healthyPods: 0,
    vulnerabilities: 0,
    criticalAlerts: 0,
  },
  securityScans: [],
  loading: {
    clusters: false,
    alerts: false,
    metrics: false,
    scans: false,
  },
  error: null,
  notifications: [],
};

// Action types
const ActionTypes = {
  SET_LOADING: 'SET_LOADING',
  SET_ERROR: 'SET_ERROR',
  SET_CLUSTERS: 'SET_CLUSTERS',
  SET_ALERTS: 'SET_ALERTS',
  SET_METRICS: 'SET_METRICS',
  SET_SECURITY_SCANS: 'SET_SECURITY_SCANS',
  ADD_NOTIFICATION: 'ADD_NOTIFICATION',
  REMOVE_NOTIFICATION: 'REMOVE_NOTIFICATION',
  UPDATE_REAL_TIME_DATA: 'UPDATE_REAL_TIME_DATA',
};

// Reducer
function appReducer(state, action) {
  switch (action.type) {
    case ActionTypes.SET_LOADING:
      return {
        ...state,
        loading: {
          ...state.loading,
          [action.payload.key]: action.payload.value,
        },
      };

    case ActionTypes.SET_ERROR:
      return {
        ...state,
        error: action.payload,
      };

    case ActionTypes.SET_CLUSTERS:
      return {
        ...state,
        clusters: action.payload,
        loading: {
          ...state.loading,
          clusters: false,
        },
      };

    case ActionTypes.SET_ALERTS:
      return {
        ...state,
        alerts: action.payload,
        loading: {
          ...state.loading,
          alerts: false,
        },
      };

    case ActionTypes.SET_METRICS:
      return {
        ...state,
        metrics: action.payload,
        loading: {
          ...state.loading,
          metrics: false,
        },
      };

    case ActionTypes.SET_SECURITY_SCANS:
      return {
        ...state,
        securityScans: action.payload,
        loading: {
          ...state.loading,
          scans: false,
        },
      };

    case ActionTypes.ADD_NOTIFICATION:
      return {
        ...state,
        notifications: [...state.notifications, action.payload],
      };

    case ActionTypes.REMOVE_NOTIFICATION:
      return {
        ...state,
        notifications: state.notifications.filter(
          (notification) => notification.id !== action.payload
        ),
      };

    case ActionTypes.UPDATE_REAL_TIME_DATA:
      const { type, data } = action.payload;
      switch (type) {
        case 'alert':
          return {
            ...state,
            alerts: [data, ...state.alerts.slice(0, 99)], // Keep last 100 alerts
          };
        case 'metrics':
          return {
            ...state,
            metrics: { ...state.metrics, ...data },
          };
        case 'scan_result':
          return {
            ...state,
            securityScans: [data, ...state.securityScans.slice(0, 49)], // Keep last 50 scans
          };
        default:
          return state;
      }

    default:
      return state;
  }
}

// Context
const AppContext = createContext();

// Provider component
export function AppProvider({ children }) {
  const [state, dispatch] = useReducer(appReducer, initialState);

  useEffect(() => {
    // Set up WebSocket event listeners for real-time updates
    websocketService.on('alert', (data) => {
      dispatch({
        type: ActionTypes.UPDATE_REAL_TIME_DATA,
        payload: { type: 'alert', data },
      });
      
      // Add notification for critical alerts
      if (data.severity === 'critical') {
        dispatch({
          type: ActionTypes.ADD_NOTIFICATION,
          payload: {
            id: Date.now(),
            type: 'error',
            message: `Critical Alert: ${data.message}`,
            timestamp: new Date(),
          },
        });
      }
    });

    websocketService.on('metrics', (data) => {
      dispatch({
        type: ActionTypes.UPDATE_REAL_TIME_DATA,
        payload: { type: 'metrics', data },
      });
    });

    websocketService.on('scan_result', (data) => {
      dispatch({
        type: ActionTypes.UPDATE_REAL_TIME_DATA,
        payload: { type: 'scan_result', data },
      });
      
      // Add notification for new vulnerabilities
      if (data.vulnerabilities && data.vulnerabilities.length > 0) {
        dispatch({
          type: ActionTypes.ADD_NOTIFICATION,
          payload: {
            id: Date.now(),
            type: 'warning',
            message: `Security scan found ${data.vulnerabilities.length} vulnerabilities`,
            timestamp: new Date(),
          },
        });
      }
    });

    return () => {
      websocketService.removeAllListeners();
    };
  }, []);

  // Action creators
  const actions = {
    setLoading: (key, value) => {
      dispatch({
        type: ActionTypes.SET_LOADING,
        payload: { key, value },
      });
    },

    setError: (error) => {
      dispatch({
        type: ActionTypes.SET_ERROR,
        payload: error,
      });
    },

    setClusters: (clusters) => {
      dispatch({
        type: ActionTypes.SET_CLUSTERS,
        payload: clusters,
      });
    },

    setAlerts: (alerts) => {
      dispatch({
        type: ActionTypes.SET_ALERTS,
        payload: alerts,
      });
    },

    setMetrics: (metrics) => {
      dispatch({
        type: ActionTypes.SET_METRICS,
        payload: metrics,
      });
    },

    setSecurityScans: (scans) => {
      dispatch({
        type: ActionTypes.SET_SECURITY_SCANS,
        payload: scans,
      });
    },

    addNotification: (notification) => {
      dispatch({
        type: ActionTypes.ADD_NOTIFICATION,
        payload: {
          ...notification,
          id: Date.now(),
          timestamp: new Date(),
        },
      });
    },

    removeNotification: (id) => {
      dispatch({
        type: ActionTypes.REMOVE_NOTIFICATION,
        payload: id,
      });
    },
  };

  return (
    <AppContext.Provider value={{ state, actions }}>
      {children}
    </AppContext.Provider>
  );
}

// Custom hook to use the context
export function useApp() {
  const context = useContext(AppContext);
  if (!context) {
    throw new Error('useApp must be used within an AppProvider');
  }
  return context;
}

export default AppContext;