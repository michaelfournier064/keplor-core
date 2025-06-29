/**
 * Keplor Core API - JavaScript API Client
 * Generated on 2025-06-29 18:02:02 UTC
 * 
 * Usage:
 * const api = new KeplorAPI('http://localhost:8080');
 * await api.auth.login({ identifier: 'user@example.com', password: 'password' });
 */

class KeplorAPI {
    constructor(baseURL = 'http://localhost:8080') {
        this.baseURL = baseURL;
        this.token = null;
    }

    // Set authentication token
    setToken(token) {
        this.token = token;
    }

    // Get authentication headers
    getAuthHeaders() {
        const headers = {
            'Content-Type': 'application/json',
        };
        
        if (this.token) {
            headers['Authorization'] = 'Bearer ' + this.token;
        }
        
        return headers;
    }

    // Make HTTP request
    async request(method, endpoint, data = null) {
        const url = this.baseURL + endpoint;
        const options = {
            method,
            headers: this.getAuthHeaders(),
        };

        if (data) {
            options.body = JSON.stringify(data);
        }

        try {
            const response = await fetch(url, options);
            const result = await response.json();

            if (!response.ok) {
                throw new Error(result.message || 'HTTP ' + response.status);
            }

            return result;
        } catch (error) {
            console.error('API request failed:', error);
            throw error;
        }
    }

    // Authentication endpoints
    auth = {
        // Register a new user
        register: async (data) => {
            return await this.request('POST', '/api/v1/auth/register', data);
        },

        // Login user
        login: async (data) => {
            const result = await this.request('POST', '/api/v1/auth/login', data);
            if (result.data && result.data.token) {
                this.setToken(result.data.token);
            }
            return result;
        },

        // Verify email
        verifyEmail: async (data) => {
            return await this.request('POST', '/api/v1/auth/verify-email', data);
        },

        // Forgot password
        forgotPassword: async (data) => {
            return await this.request('POST', '/api/v1/auth/forgot-password', data);
        },

        // Reset password
        resetPassword: async (data) => {
            return await this.request('POST', '/api/v1/auth/reset-password', data);
        },

        // Update user profile
        updateUser: async (data) => {
            return await this.request('PUT', '/api/v1/auth/update', data);
        },

        // Delete account
        deleteAccount: async (data) => {
            return await this.request('DELETE', '/api/v1/auth/delete', data);
        },

        // Logout (clear token)
        logout: () => {
            this.token = null;
        }
    };

    // Token management
    tokens = {
        // Generate new token
        generate: async (data) => {
            return await this.request('POST', '/api/v1/tokens/generate', data);
        },

        // Validate token
        validate: async (data) => {
            return await this.request('POST', '/api/v1/tokens/validate', data);
        }
    };

    // Email operations
    email = {
        // Send email
        send: async (data) => {
            return await this.request('POST', '/api/v1/email/send', data);
        }
    };

    // Health checks
    health = {
        // Get health status
        check: async () => {
            return await this.request('GET', '/api/v1/health');
        },

        // Simple health check
        simple: async () => {
            return await this.request('GET', '/api/v1/health/simple');
        },

        // Readiness check
        readiness: async () => {
            return await this.request('GET', '/api/v1/health/readiness');
        }
    };
}

// Export for different environments
if (typeof module !== 'undefined' && module.exports) {
    // Node.js
    module.exports = KeplorAPI;
} else if (typeof window !== 'undefined') {
    // Browser
    window.KeplorAPI = KeplorAPI;
}

// Example usage:
/*
const api = new KeplorAPI('http://localhost:8080');

// Register a new user
try {
    const registerResult = await api.auth.register({
        email: 'user@example.com',
        username: 'username123',
        password: 'securepassword123',
        theme: 'dark'
    });
    console.log('Registration successful:', registerResult);
} catch (error) {
    console.error('Registration failed:', error);
}

// Login
try {
    const loginResult = await api.auth.login({
        identifier: 'user@example.com',
        password: 'securepassword123'
    });
    console.log('Login successful:', loginResult);
} catch (error) {
    console.error('Login failed:', error);
}

// Update user profile (requires authentication)
try {
    const updateResult = await api.auth.updateUser({
        email: 'newemail@example.com',
        theme: 'light'
    });
    console.log('Update successful:', updateResult);
} catch (error) {
    console.error('Update failed:', error);
}
*/
