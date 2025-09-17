import { io } from 'socket.io-client';

class WebSocketService {
  constructor() {
    this.socket = null;
    this.isConnected = false;
    this.reconnectAttempts = 0;
    this.maxReconnectAttempts = 5;
    this.reconnectDelay = 1000;
    this.listeners = new Map();
  }

  connect() {
    if (this.socket && this.socket.connected) {
      return;
    }

    const serverUrl = process.env.REACT_APP_WS_URL || 'http://localhost:8080';
    
    this.socket = io(serverUrl, {
      transports: ['websocket', 'polling'],
      timeout: 20000,
      reconnection: true,
      reconnectionAttempts: this.maxReconnectAttempts,
      reconnectionDelay: this.reconnectDelay,
      reconnectionDelayMax: 5000,
      maxHttpBufferSize: 1e6,
    });

    this.setupEventListeners();
  }

  setupEventListeners() {
    if (!this.socket) return;

    this.socket.on('connect', () => {
      console.log('WebSocket connected:', this.socket.id);
      this.isConnected = true;
      this.reconnectAttempts = 0;
      this.emit('connect');
      
      // Subscribe to all events
      this.socket.emit('subscribe', { events: ['alerts', 'metrics', 'scans'] });
    });

    this.socket.on('disconnect', (reason) => {
      console.log('WebSocket disconnected:', reason);
      this.isConnected = false;
      this.emit('disconnect', reason);
    });

    this.socket.on('connect_error', (error) => {
      console.error('WebSocket connection error:', error);
      this.reconnectAttempts++;
      this.emit('connect_error', error);
    });

    this.socket.on('reconnect', (attemptNumber) => {
      console.log('WebSocket reconnected after', attemptNumber, 'attempts');
      this.emit('reconnect', attemptNumber);
    });

    this.socket.on('reconnect_error', (error) => {
      console.error('WebSocket reconnection error:', error);
      this.emit('reconnect_error', error);
    });

    this.socket.on('reconnect_failed', () => {
      console.error('WebSocket reconnection failed');
      this.emit('reconnect_failed');
    });

    // Application-specific events
    this.socket.on('alert', (data) => {
      console.log('Received alert:', data);
      this.emit('alert', data);
    });

    this.socket.on('metrics', (data) => {
      console.log('Received metrics:', data);
      this.emit('metrics', data);
    });

    this.socket.on('scan_result', (data) => {
      console.log('Received scan result:', data);
      this.emit('scan_result', data);
    });

    this.socket.on('pod_status', (data) => {
      console.log('Received pod status:', data);
      this.emit('pod_status', data);
    });

    this.socket.on('cluster_event', (data) => {
      console.log('Received cluster event:', data);
      this.emit('cluster_event', data);
    });

    this.socket.on('notification', (data) => {
      console.log('Received notification:', data);
      this.emit('notification', data);
    });

    // Handle pong responses
    this.socket.on('pong', (data) => {
      console.log('Received pong:', data);
      this.emit('pong', data);
    });
  }

  disconnect() {
    if (this.socket) {
      this.socket.disconnect();
      this.socket = null;
      this.isConnected = false;
    }
  }

  // Event emitter methods
  on(event, callback) {
    if (!this.listeners.has(event)) {
      this.listeners.set(event, []);
    }
    this.listeners.get(event).push(callback);
  }

  off(event, callback) {
    if (this.listeners.has(event)) {
      const callbacks = this.listeners.get(event);
      const index = callbacks.indexOf(callback);
      if (index > -1) {
        callbacks.splice(index, 1);
      }
    }
  }

  emit(event, data) {
    if (this.listeners.has(event)) {
      this.listeners.get(event).forEach(callback => {
        try {
          callback(data);
        } catch (error) {
          console.error('Error in WebSocket event callback:', error);
        }
      });
    }
  }

  removeAllListeners(event) {
    if (event) {
      this.listeners.delete(event);
    } else {
      this.listeners.clear();
    }
  }

  // Send methods
  send(event, data) {
    if (this.socket && this.isConnected) {
      this.socket.emit(event, data);
    } else {
      console.warn('WebSocket not connected, cannot send:', event, data);
    }
  }

  // Specific send methods
  ping() {
    this.send('ping', { timestamp: Date.now() });
  }

  subscribe(events) {
    this.send('subscribe', { events });
  }

  unsubscribe(events) {
    this.send('unsubscribe', { events });
  }

  triggerScan(namespace) {
    this.send('trigger_scan', { namespace });
  }

  acknowledgeAlert(alertId) {
    this.send('acknowledge_alert', { alertId });
  }

  // Utility methods
  getConnectionStatus() {
    return {
      connected: this.isConnected,
      socketId: this.socket?.id,
      reconnectAttempts: this.reconnectAttempts,
    };
  }

  // Health check with ping/pong
  async healthCheck() {
    return new Promise((resolve, reject) => {
      if (!this.isConnected) {
        reject(new Error('WebSocket not connected'));
        return;
      }

      const timeout = setTimeout(() => {
        this.off('pong', pongHandler);
        reject(new Error('Health check timeout'));
      }, 5000);

      const pongHandler = () => {
        clearTimeout(timeout);
        this.off('pong', pongHandler);
        resolve(true);
      };

      this.on('pong', pongHandler);
      this.ping();
    });
  }
}

// Create and export singleton instance
export const websocketService = new WebSocketService();
export default websocketService;