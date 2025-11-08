import axios from 'axios';

const API_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

const api = axios.create({
  baseURL: API_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add token to requests
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

export interface User {
  id: string;
  username: string;
  email: string;
  created_at: string;
  updated_at: string;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  username: string;
  email: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  user: User;
}

export interface ExecuteRequest {
  language: string;
  code: string;
}

export interface ExecuteResponse {
  output: string;
  error: string;
  status: string;
}

export interface Execution {
  id: string;
  user_id: string;
  language: string;
  code: string;
  output: string;
  error: string;
  status: string;
  created_at: string;
}

export interface ExecutionHistoryResponse {
  executions: Execution[];
  page: number;
  limit: number;
  total: number;
}

export const authAPI = {
  register: (data: RegisterRequest) => api.post<LoginResponse>('/api/auth/register', data),
  login: (data: LoginRequest) => api.post<LoginResponse>('/api/auth/login', data),
  getCurrentUser: () => api.get<User>('/api/auth/me'),
};

export const codeAPI = {
  execute: (data: ExecuteRequest) => api.post<ExecuteResponse>('/api/execute', data),
  getHistory: (page = 1, limit = 20) =>
    api.get<ExecutionHistoryResponse>(`/api/executions?page=${page}&limit=${limit}`),
};

export default api;
