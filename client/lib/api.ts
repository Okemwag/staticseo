const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

export class APIError extends Error {
  constructor(
    message: string,
    public status: number,
    public data?: any
  ) {
    super(message);
    this.name = 'APIError';
  }
}

export async function apiRequest<T = any>(
  endpoint: string,
  options: RequestInit = {}
): Promise<T> {
  const token = typeof window !== 'undefined' ? localStorage.getItem('access_token') : null;

  const headers = new Headers(options.headers);
  if (!headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }

  if (token) {
    headers.set('Authorization', `Bearer ${token}`);
  }

  const response = await fetch(`${API_BASE_URL}${endpoint}`, {
    ...options,
    headers,
  });

  const data = await response.json().catch(() => null);

  if (!response.ok) {
    throw new APIError(
      data?.message || data?.error || `API error: ${response.statusText}`,
      response.status,
      data
    );
  }

  return data;
}

// Auth API
export const authAPI = {
  signup: async (data: {
    email: string;
    password: string;
    name: string;
    org_name: string;
  }) => {
    return apiRequest<{
      access_token: string;
      refresh_token: string;
      user: {
        id: string;
        org_id: string;
        email: string;
        name: string;
        email_verified_at: string | null;
        created_at: string;
        updated_at: string;
      };
    }>('/v1/auth/signup', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  },

  login: async (data: { email: string; password: string }) => {
    return apiRequest<{
      access_token: string;
      refresh_token: string;
      user: {
        id: string;
        org_id: string;
        email: string;
        name: string;
        email_verified_at: string | null;
        created_at: string;
        updated_at: string;
      };
    }>('/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  },

  logout: async (refreshToken: string) => {
    return apiRequest('/v1/auth/logout', {
      method: 'POST',
      body: JSON.stringify({ refresh_token: refreshToken }),
    });
  },

  refresh: async (refreshToken: string) => {
    return apiRequest<{
      access_token: string;
      refresh_token: string;
      user: {
        id: string;
        org_id: string;
        email: string;
        name: string;
        email_verified_at: string | null;
        created_at: string;
        updated_at: string;
      };
    }>('/v1/auth/refresh', {
      method: 'POST',
      body: JSON.stringify({ refresh_token: refreshToken }),
    });
  },

  me: async () => {
    return apiRequest<{
      id: string;
      org_id: string;
      email: string;
      name: string;
      email_verified_at: string | null;
      created_at: string;
      updated_at: string;
    }>('/v1/auth/me');
  },

  requestPasswordReset: async (email: string) => {
    return apiRequest('/v1/auth/request-password-reset', {
      method: 'POST',
      body: JSON.stringify({ email }),
    });
  },

  resetPassword: async (token: string, newPassword: string) => {
    return apiRequest('/v1/auth/reset-password', {
      method: 'POST',
      body: JSON.stringify({ token, new_password: newPassword }),
    });
  },
};

// Types
export interface Site {
  id: string;
  org_id: string;
  name: string;
  base_url: string;
  business_type: string;
  country: string;
  status: string;
  created_at: string;
  updated_at: string;
  last_audit_at: string | null;
}

export interface AuditRun {
  id: string;
  site_id: string;
  org_id: string;
  status: string;
  run_type: string;
  plan_snapshot: string;
  started_at: string | null;
  finished_at: string | null;
  error_summary?: string;
  urls_discovered: number;
  urls_crawled: number;
  urls_rendered: number;
  findings_count: number;
  critical_count: number;
  created_at: string;
  updated_at: string;
}

// Sites API
export const sitesAPI = {
  getSites: async () => {
    const response = await apiRequest<{ sites: Site[] }>('/v1/sites');
    return response.sites;
  },

  getSite: async (id: string) => {
    return apiRequest<Site>(`/v1/sites/${id}`);
  },

  createSite: async (data: {
    name: string;
    base_url: string;
    business_type: string;
    country: string;
  }) => {
    return apiRequest<Site>('/v1/sites', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  },

  updateSite: async (id: string, data: {
    name?: string;
    status?: string;
    business_type?: string;
    country?: string;
  }) => {
    return apiRequest<Site>(`/v1/sites/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(data),
    });
  },

  deleteSite: async (id: string) => {
    return apiRequest(`/v1/sites/${id}`, {
      method: 'DELETE',
    });
  },
};

// Audits API
export const auditsAPI = {
  getAuditRuns: async (siteId: string) => {
    const response = await apiRequest<{ runs: AuditRun[]; total: number }>(`/v1/sites/${siteId}/runs`);
    return response.runs;
  },

  getAuditRun: async (siteId: string, runId: string) => {
    return apiRequest<AuditRun>(`/v1/sites/${siteId}/runs/${runId}`);
  },

  startAudit: async (siteId: string, runType: string = 'one_time') => {
    return apiRequest<AuditRun>(`/v1/sites/${siteId}/runs`, {
      method: 'POST',
      body: JSON.stringify({ run_type: runType }),
    });
  },
};

// Convenience exports for backward compatibility
export const getSites = sitesAPI.getSites;
export const getSite = sitesAPI.getSite;
export const createSite = (baseUrl: string, name: string, businessType: string, country: string) =>
  sitesAPI.createSite({ name, base_url: baseUrl, business_type: businessType, country });
export const updateSite = sitesAPI.updateSite;
export const deleteSite = sitesAPI.deleteSite;
export const getAuditRuns = auditsAPI.getAuditRuns;
export const getAuditRun = auditsAPI.getAuditRun;
export const startAudit = auditsAPI.startAudit;
