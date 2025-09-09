import axios from 'axios';

// Create shared axios instance with base configuration
export const apiClient = axios.create({
    baseURL: 'http://127.0.0.1:8080',
    timeout: 5000,
    headers: {
        'Content-Type': 'application/json',
    },
});

// Add response interceptor for global error handling
apiClient.interceptors.response.use(
    (response) => response,
    (error) => {
        console.error('API Error:', error.response?.data || error.message);
        return Promise.reject(error);
    }
);

// Add request interceptor for logging (optional)
apiClient.interceptors.request.use(
    (config) => {
        console.log(`API Request: ${config.method?.toUpperCase()} ${config.url}`);
        return config;
    },
    (error) => Promise.reject(error)
);
