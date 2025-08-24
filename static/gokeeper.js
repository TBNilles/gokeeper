/**
 * GoKeeper - JavaScript Authentication Client
 * A client library for interacting with the GoKeeper authentication service
 */
class GoKeeper {
    constructor(baseUrl = '') {
        this.baseUrl = baseUrl || window.location.origin;
        this.apiBase = `${this.baseUrl}/api/auth`;
        this._user = null;
        this._isAuthenticated = false;
        this._authCheckPromise = null;
        
        // Auto-validate session on instantiation
        this.validateSession();
    }

    /**
     * Read-only user properties
     */
    get user() {
        return this._user ? {
            first_name: this._user.first_name || '',
            last_name: this._user.last_name || '',
            roles: this._user.roles || [],
            username: this._user.username || '',
            email: this._user.email || '',
            id: this._user.id || ''
        } : null;
    }

    get isAuthenticated() {
        return this._isAuthenticated;
    }

    /**
     * Authenticate user with username and password
     * @param {string} username 
     * @param {string} password 
     * @returns {Promise<boolean>} Success status
     */
    async authenticate(username, password) {
        try {
            const response = await this._makeRequest('/authenticate', {
                method: 'POST',
                body: JSON.stringify({
                    username: username,
                    password: password
                })
            });

            const data = await response.json();
            
            if (response.ok && data.success) {
                this._user = data.user;
                this._isAuthenticated = true;
                this._dispatchAuthEvent('login', this.user);
                return true;
            } else {
                this._user = null;
                this._isAuthenticated = false;
                console.warn('Authentication failed:', data.error || 'Unknown error');
                return false;
            }
        } catch (error) {
            console.error('Authentication error:', error);
            this._user = null;
            this._isAuthenticated = false;
            return false;
        }
    }

    /**
     * Validate current session
     * @returns {Promise<boolean>} Validation status
     */
    async validateSession() {
        // Prevent multiple simultaneous validation requests
        if (this._authCheckPromise) {
            return await this._authCheckPromise;
        }

        this._authCheckPromise = this._performValidation();
        const result = await this._authCheckPromise;
        this._authCheckPromise = null;
        return result;
    }

    async _performValidation() {
        try {
            const response = await this._makeRequest('/validate', {
                method: 'GET'
            });

            const data = await response.json();
            
            if (response.ok && data.valid) {
                this._user = data.user;
                this._isAuthenticated = true;
                return true;
            } else {
                this._user = null;
                this._isAuthenticated = false;
                if (response.status === 401) {
                    this._dispatchAuthEvent('session-expired');
                }
                return false;
            }
        } catch (error) {
            console.error('Session validation error:', error);
            this._user = null;
            this._isAuthenticated = false;
            return false;
        }
    }

    /**
     * Check if user can access a specific resource
     * @param {string} resource - Resource name
     * @param {string} action - Action to perform (optional, defaults to 'read')
     * @returns {Promise<boolean>} Authorization status
     */
    async resourceAuthenticate(resource, action = 'read') {
        try {
            const response = await this._makeRequest('/resource-authenticate', {
                method: 'POST',
                body: JSON.stringify({
                    resource: resource,
                    action: action
                })
            });

            const data = await response.json();
            return response.ok && data.authorized;
        } catch (error) {
            console.error('Resource authentication error:', error);
            return false;
        }
    }

    /**
     * Check if user has a specific role
     * @param {string} role - Role to check
     * @returns {boolean}
     */
    hasRole(role) {
        return this._user && this._user.roles && this._user.roles.includes(role);
    }

    /**
     * Check if user has any of the specified roles
     * @param {string[]} roles - Array of roles to check
     * @returns {boolean}
     */
    hasAnyRole(roles) {
        if (!this._user || !this._user.roles) {
            return false;
        }
        return roles.some(role => this._user.roles.includes(role));
    }

    /**
     * Logout user
     * @returns {Promise<boolean>} Success status
     */
    async logout() {
        try {
            const response = await this._makeRequest('/logout', {
                method: 'POST'
            });

            // Clear local state regardless of response
            this._user = null;
            this._isAuthenticated = false;
            this._dispatchAuthEvent('logout');

            return response.ok;
        } catch (error) {
            console.error('Logout error:', error);
            // Still clear local state
            this._user = null;
            this._isAuthenticated = false;
            this._dispatchAuthEvent('logout');
            return false;
        }
    }

    /**
     * Add event listener for authentication events
     * Events: 'login', 'logout', 'session-expired'
     * @param {string} event 
     * @param {function} callback 
     */
    on(event, callback) {
        if (!this._eventListeners) {
            this._eventListeners = {};
        }
        if (!this._eventListeners[event]) {
            this._eventListeners[event] = [];
        }
        this._eventListeners[event].push(callback);
    }

    /**
     * Remove event listener
     * @param {string} event 
     * @param {function} callback 
     */
    off(event, callback) {
        if (!this._eventListeners || !this._eventListeners[event]) {
            return;
        }
        const index = this._eventListeners[event].indexOf(callback);
        if (index > -1) {
            this._eventListeners[event].splice(index, 1);
        }
    }

    /**
     * Automatically authenticate if no session exists
     * This would typically redirect to a login page in a real application
     * @returns {Promise<boolean>}
     */
    async autoAuthenticate() {
        const isValid = await this.validateSession();
        if (!isValid) {
            // In a real application, you might redirect to login page here
            console.info('No valid session found. Please authenticate.');
            this._dispatchAuthEvent('auth-required');
        }
        return isValid;
    }

    /**
     * Make HTTP request to the API
     * @private
     */
    async _makeRequest(endpoint, options = {}) {
        const url = `${this.apiBase}${endpoint}`;
        const defaultOptions = {
            credentials: 'include', // Include cookies
            headers: {
                'Content-Type': 'application/json',
                'Accept': 'application/json'
            }
        };

        const finalOptions = {
            ...defaultOptions,
            ...options,
            headers: {
                ...defaultOptions.headers,
                ...(options.headers || {})
            }
        };

        return fetch(url, finalOptions);
    }

    /**
     * Dispatch authentication events
     * @private
     */
    _dispatchAuthEvent(eventType, data = null) {
        if (!this._eventListeners || !this._eventListeners[eventType]) {
            return;
        }

        this._eventListeners[eventType].forEach(callback => {
            try {
                callback(data);
            } catch (error) {
                console.error(`Error in ${eventType} event listener:`, error);
            }
        });
    }

    /**
     * Utility method to check resource access and show/hide elements
     * @param {string} resource 
     * @param {string} action 
     * @param {HTMLElement} element 
     */
    async toggleElementByAccess(resource, action, element) {
        const hasAccess = await this.resourceAuthenticate(resource, action);
        if (element) {
            element.style.display = hasAccess ? 'block' : 'none';
        }
        return hasAccess;
    }

    /**
     * Utility method to check role and show/hide elements
     * @param {string|string[]} roles 
     * @param {HTMLElement} element 
     */
    toggleElementByRole(roles, element) {
        const roleArray = Array.isArray(roles) ? roles : [roles];
        const hasRole = this.hasAnyRole(roleArray);
        if (element) {
            element.style.display = hasRole ? 'block' : 'none';
        }
        return hasRole;
    }

    /**
     * Get user info (alias for user getter)
     * @deprecated Use the user getter instead
     */
    getUserInfo() {
        return this.user;
    }

    /**
     * Check authentication status (alias for isAuthenticated getter)
     * @deprecated Use the isAuthenticated getter instead
     */
    isLoggedIn() {
        return this.isAuthenticated;
    }
}

// Export for both CommonJS and ES modules
if (typeof module !== 'undefined' && module.exports) {
    module.exports = GoKeeper;
}
if (typeof window !== 'undefined') {
    window.GoKeeper = GoKeeper;
}
