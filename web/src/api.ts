const API_BASE = import.meta.env.VITE_API_URL || 'http://localhost:8080';

function getToken(): string {
  return localStorage.getItem('token') || '';
}

function setToken(token: string) {
  localStorage.setItem('token', token);
}

function clearToken() {
  localStorage.removeItem('token');
  localStorage.removeItem('user');
}

async function request<T>(url: string, options: RequestInit = {}): Promise<T> {
  const token = getToken();
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string>),
  };
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const response = await fetch(`${API_BASE}${url}`, { ...options, headers });

  const data = await response.json();
  if (data.code !== 0) {
    if (data.code === 10002) {
      clearToken();
      window.location.href = '/login';
    }
    throw new Error(data.message || 'Request failed');
  }
  return data.data as T;
}

// Auth API
export const authAPI = {
  register: (username: string, email: string, password: string) =>
    request<{ user_id: number; username: string; token: string }>('/api/v1/auth/register', {
      method: 'POST',
      body: JSON.stringify({ username, email, password }),
    }).then(data => {
      setToken(data.token);
      localStorage.setItem('user', JSON.stringify({ id: data.user_id, username: data.username }));
      return data;
    }),

  login: (email: string, password: string) =>
    request<{ user_id: number; username: string; token: string }>('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    }).then(data => {
      setToken(data.token);
      localStorage.setItem('user', JSON.stringify({ id: data.user_id, username: data.username }));
      return data;
    }),
};

// Interview API
export const interviewAPI = {
  create: (params: { role_type: string; difficulty: string; interviewer_style?: string; duration_minutes: number }) =>
    request<{ interview_id: number; status: string }>('/api/v1/interviews', {
      method: 'POST',
      body: JSON.stringify(params),
    }),

  list: (page = 1, size = 10) =>
    request<{ list: any[]; total: number }>('/api/v1/interviews', {
      method: 'GET',
    }),

  getById: (id: number) =>
    request<{ interview: any; messages: any[] }>(`/api/v1/interviews/${id}`),

  getReport: (id: number) =>
    request<any>(`/api/v1/interviews/${id}/report`),
};

// Question API
export const questionAPI = {
  list: (params?: { role_type?: string; difficulty?: string; type?: string }) => {
    const searchParams = new URLSearchParams();
    if (params?.role_type) searchParams.set('role_type', params.role_type);
    if (params?.difficulty) searchParams.set('difficulty', params.difficulty);
    if (params?.type) searchParams.set('type', params.type);
    return request<{ list: any[]; total: number }>(`/api/v1/questions?${searchParams.toString()}`);
  },
};

// Code API
export const codeAPI = {
  execute: (code: string, language: string, testCases?: any[]) =>
    request<any>('/api/v1/code/execute', {
      method: 'POST',
      body: JSON.stringify({ code, language, test_cases: testCases || [] }),
    }),
};

// User API
export const userAPI = {
  getProfile: () =>
    request<{ user: any; total_interviews: number }>('/api/v1/user/profile'),
};

// WebSocket helper
export function createInterviewWS(interviewId: number): WebSocket {
  const token = getToken();
  const wsUrl = API_BASE.replace('http', 'ws');
  return new WebSocket(`${wsUrl}/ws/interview/${interviewId}?token=${token}`);
}

export { getToken, setToken, clearToken, API_BASE };
