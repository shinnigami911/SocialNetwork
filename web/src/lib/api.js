import axios from 'axios';
import { get } from 'svelte/store';
import { token } from '../stores/auth';

const api = axios.create({
    baseURL: 'http://localhost:3000/v1', // Adjust if backend port differs
    headers: {
        'Content-Type': 'application/json',
    },
});

// Request interceptor to add token
api.interceptors.request.use(
    (config) => {
        const t = get(token);
        console.log("Current Token in interceptor:", t, typeof t);
        if (t && typeof t === 'string' && t !== '[object Object]') {
            config.headers.Authorization = `Bearer ${t}`;
        }
        return config;
    },
    (error) => Promise.reject(error)
);

// Response interceptor to handle 401 (logout)
api.interceptors.response.use(
    (response) => response,
    (error) => {
        if (error.response && error.response.status === 401) {
            // Implement logout logic here if needed
            // token.set(null); 
        }
        return Promise.reject(error);
    }
);

export default api;
