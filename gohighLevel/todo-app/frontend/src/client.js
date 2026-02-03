// client.js - ConnectRPC client setup
// This file creates the client to communicate with the backend

import { createConnectTransport } from "@connectrpc/connect-web";
import { createClient } from "@connectrpc/connect";
import { TodoService } from "./gen/todo/v1/todo_connect";

// Get backend URL from environment or use default
// In Kubernetes, nginx proxies requests to the backend service
// Empty string means requests are made relative to the current origin
const BACKEND_URL = import.meta.env.VITE_BACKEND_URL || "";

// Create the transport layer
// This handles the HTTP communication with the backend
const transport = createConnectTransport({
  baseUrl: BACKEND_URL,
});

// Create and export the TodoService client
// This provides type-safe methods matching our proto definition
export const todoClient = createClient(TodoService, transport);
