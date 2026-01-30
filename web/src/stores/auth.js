import { writable } from 'svelte/store';

// Get token from localStorage if it exists
let storedToken = localStorage.getItem('token');
if (storedToken === '[object Object]') {
    localStorage.removeItem('token');
    storedToken = null;
}
const storedUser = localStorage.getItem('user');

export const token = writable(storedToken);
export const user = writable(storedUser ? JSON.parse(storedUser) : null);
export const isAuthenticated = writable(!!storedToken && storedToken !== '[object Object]');

// Update localStorage when stores change
token.subscribe((value) => {
    if (value) {
        localStorage.setItem('token', value);
        isAuthenticated.set(true);
    } else {
        localStorage.removeItem('token');
        isAuthenticated.set(false);
    }
});

user.subscribe((value) => {
    if (value) {
        localStorage.setItem('user', JSON.stringify(value));
    } else {
        localStorage.removeItem('user');
    }
});
