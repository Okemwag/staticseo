import { authAPI } from './api';

export interface User {
  id: string;
  org_id: string;
  email: string;
  name: string;
  email_verified_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface AuthTokens {
  access_token: string;
  refresh_token: string;
}

// Token storage
export const tokenStorage = {
  getAccessToken: (): string | null => {
    if (typeof window === 'undefined') return null;
    return localStorage.getItem('access_token');
  },

  getRefreshToken: (): string | null => {
    if (typeof window === 'undefined') return null;
    return localStorage.getItem('refresh_token');
  },

  setTokens: (tokens: AuthTokens): void => {
    if (typeof window === 'undefined') return;
    localStorage.setItem('access_token', tokens.access_token);
    localStorage.setItem('refresh_token', tokens.refresh_token);
  },

  clearTokens: (): void => {
    if (typeof window === 'undefined') return;
    localStorage.removeItem('access_token');
    localStorage.removeItem('refresh_token');
    localStorage.removeItem('user');
  },

  getUser: (): User | null => {
    if (typeof window === 'undefined') return null;
    const userStr = localStorage.getItem('user');
    if (!userStr) return null;
    try {
      return JSON.parse(userStr);
    } catch {
      return null;
    }
  },

  setUser: (user: User): void => {
    if (typeof window === 'undefined') return;
    localStorage.setItem('user', JSON.stringify(user));
  },
};

// Auth actions
export const auth = {
  signup: async (data: {
    email: string;
    password: string;
    name: string;
    orgName: string;
  }) => {
    const response = await authAPI.signup({
      email: data.email,
      password: data.password,
      name: data.name,
      org_name: data.orgName,
    });

    tokenStorage.setTokens({
      access_token: response.access_token,
      refresh_token: response.refresh_token,
    });
    tokenStorage.setUser(response.user);

    return response;
  },

  login: async (email: string, password: string) => {
    const response = await authAPI.login({ email, password });

    tokenStorage.setTokens({
      access_token: response.access_token,
      refresh_token: response.refresh_token,
    });
    tokenStorage.setUser(response.user);

    return response;
  },

  logout: async () => {
    const refreshToken = tokenStorage.getRefreshToken();
    if (refreshToken) {
      try {
        await authAPI.logout(refreshToken);
      } catch (error) {
        // Ignore errors on logout
        console.error('Logout error:', error);
      }
    }
    tokenStorage.clearTokens();
  },

  refresh: async () => {
    const refreshToken = tokenStorage.getRefreshToken();
    if (!refreshToken) {
      throw new Error('No refresh token available');
    }

    const response = await authAPI.refresh(refreshToken);

    tokenStorage.setTokens({
      access_token: response.access_token,
      refresh_token: response.refresh_token,
    });
    tokenStorage.setUser(response.user);

    return response;
  },

  getCurrentUser: async () => {
    // Try to get from cache first
    const cachedUser = tokenStorage.getUser();
    if (cachedUser) return cachedUser;

    // Fetch from API
    const user = await authAPI.me();
    tokenStorage.setUser(user);
    return user;
  },

  isAuthenticated: (): boolean => {
    return !!tokenStorage.getAccessToken();
  },

  requestPasswordReset: async (email: string) => {
    return authAPI.requestPasswordReset(email);
  },

  resetPassword: async (token: string, newPassword: string) => {
    return authAPI.resetPassword(token, newPassword);
  },
};
