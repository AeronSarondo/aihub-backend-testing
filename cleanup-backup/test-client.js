// Simple WebSocket test client for the backend
// Usage:
//   node test-client.js wss://aeronsarondo.site/ws
// or
//   WS_URL=wss://aeronsarondo.site/ws node test-client.js

const WebSocket = require('ws');

const url = process.argv[2] || process.env.WS_URL || 'ws://localhost:8080/ws';

const ws = new WebSocket(url);

ws.on('open', () => {
  console.log('connected to', url);
  console.log('sending: ping');
  ws.send('ping');
});

ws.on('message', (data) => {
  console.log('received:', data.toString());
  ws.close();
});

ws.on('error', (err) => {
  console.error('websocket error:', err.message || err);
  process.exitCode = 1;
});

ws.on('close', () => {
  // allow process to exit
});
