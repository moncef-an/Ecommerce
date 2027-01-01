import axios, { type InternalAxiosRequestConfig } from 'axios';
import { APP_CONFIG } from './config';

/**
 * Centralized Axios API client instance
 * Uses APP_CONFIG.apiBaseUrl (default '/api/v1') which Vite proxies to http://localhost:3030
 */
export const apiClient = axios.create({
  baseURL: APP_CONFIG.apiBaseUrl,
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Attach Authorization Bearer token automatically if logged in
apiClient.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const token = localStorage.getItem('novastore_token');
    if (token && config.headers) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);

// State tracking for seamless token refresh
let isRefreshing = false;
let failedQueue: Array<{
  resolve: (token: string) => void;
  reject: (err: unknown) => void;
}> = [];

const processQueue = (error: unknown, token: string | null = null) => {
  failedQueue.forEach((promise) => {
    if (error) {
      promise.reject(error);
    } else if (token) {
      promise.resolve(token);
    }
  });
  failedQueue = [];
};

// Response interceptor with automatic silent token refresh
apiClient.interceptors.response.use(
  (response) => response,
  async (error) => {
    const originalRequest = error.config;

    // Check if error is 401 Unauthorized and not an auth endpoint
    if (error.response?.status === 401 && originalRequest && !originalRequest._retry) {
      const isAuthEndpoint = originalRequest.url?.includes('/auth/');
      if (isAuthEndpoint) {
        return Promise.reject(error);
      }

      const refreshToken = localStorage.getItem('novastore_refreshtoken');
      if (!refreshToken) {
        window.dispatchEvent(new CustomEvent('novastore:unauthorized'));
        return Promise.reject(error);
      }

      if (isRefreshing) {
        // Queue parallel requests until refresh finishes
        return new Promise((resolve, reject) => {
          failedQueue.push({ resolve, reject });
        })
          .then((token) => {
            originalRequest.headers.Authorization = `Bearer ${token}`;
            return apiClient(originalRequest);
          })
          .catch((err) => Promise.reject(err));
      }

      originalRequest._retry = true;
      isRefreshing = true;

      try {
        // Direct refresh call using fresh axios instance to avoid interceptor recursion
        const refreshResponse = await axios.post<{
          accesstoken: string;
          refreshtoken: string;
          refreshId: string;
        }>(`${APP_CONFIG.apiBaseUrl}/auth/refresh`, {
          refreshtoken: refreshToken,
        });

        const { accesstoken, refreshtoken: newRefreshToken, refreshId } = refreshResponse.data;

        localStorage.setItem('novastore_token', accesstoken);
        localStorage.setItem('novastore_refreshtoken', newRefreshToken);
        localStorage.setItem('novastore_refresh_id', refreshId);

        processQueue(null, accesstoken);
        originalRequest.headers.Authorization = `Bearer ${accesstoken}`;
        return apiClient(originalRequest);
      } catch (refreshErr) {
        processQueue(refreshErr, null);
        window.dispatchEvent(new CustomEvent('novastore:unauthorized'));
        return Promise.reject(refreshErr);
      } finally {
        isRefreshing = false;
      }
    }

    return Promise.reject(error);
  }
);

/**
 * Standard backend error response shape from Go Fiber
 */
export interface ApiErrorResponse {
  error?: string;
  message?: string;
}

/**
 * Extract human-readable error messages from unknown Axios or standard JS errors
 */
export function getErrorMessage(error: unknown): string {
  if (axios.isAxiosError(error)) {
    const serverData = error.response?.data as ApiErrorResponse | undefined;
    if (serverData?.error) {
      return serverData.error;
    }
    if (serverData?.message) {
      return serverData.message;
    }
    if (error.code === 'ECONNABORTED') {
      return 'Request timed out. Please check if the server is reachable.';
    }
    if (!error.response) {
      return 'Unable to reach the server. Please check your internet or server connection.';
    }
    return `Server error (${error.response.status}): ${error.message}`;
  }

  if (error instanceof Error) {
    return error.message;
  }

  return 'An unexpected error occurred. Please try again.';
}
