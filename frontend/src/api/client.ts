import axios from 'axios';

const API_BASE = import.meta.env.VITE_API_URL || '';

const api = axios.create({
  baseURL: `${API_BASE}/api`,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Attach JWT token to every request
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Handle 401 responses
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token');
      localStorage.removeItem('user');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

// --- Auth ---
export interface User {
  id: string;
  username: string;
  email: string;
  role: 'student' | 'teacher' | 'admin';
  created_at: string;
}

export interface AuthResponse {
  token: string;
  user: User;
}

export const authApi = {
  register: (data: { username: string; email: string; password: string; role: string }) =>
    api.post<AuthResponse>('/auth/register', data),
  login: (data: { username: string; password: string }) =>
    api.post<AuthResponse>('/auth/login', data),
  me: () => api.get<User>('/auth/me'),
};

// --- Assignments ---
export interface Assignment {
  id: string;
  name: string;
  description: string;
  language: 'java' | 'golang' | 'python';
  teacher_id: string;
  teacher?: User;
  due_date?: string;
  max_memory_mb: number;
  timeout_seconds: number;
  active: boolean;
  created_at: string;
}

export const assignmentApi = {
  list: () => api.get<Assignment[]>('/assignments'),
  get: (id: string) => api.get<Assignment>(`/assignments/${id}`),
  create: (data: FormData) =>
    api.post<Assignment>('/assignments', data, {
      headers: { 'Content-Type': 'multipart/form-data' },
    }),
  update: (id: string, data: Partial<Assignment>) =>
    api.put<Assignment>(`/assignments/${id}`, data),
  delete: (id: string) => api.delete(`/assignments/${id}`),
};

// --- Submissions ---
export interface Submission {
  id: string;
  assignment_id: string;
  assignment?: Assignment;
  group_id: string;
  group?: {
    id: string;
    members?: { user: User }[];
  };
  status: 'submitted' | 'building' | 'validated' | 'failed' | 'timeout' | 'error';
  status_message?: string;
  submitted_at: string;
  created_at: string;
  build_started_at?: string;
  build_finished_at?: string;
}

export interface SubmissionReport {
  id: string;
  submission_id: string;
  indicator: 'structure' | 'compilation' | 'tests';
  status: 'ok' | 'nok';
  progress: number;
  goal: number;
  message?: string;
}

export interface TestReport {
  id: string;
  submission_id: string;
  test_name: string;
  class_name?: string;
  passed: boolean;
  error_message?: string;
  duration_ms: number;
}

export interface BuildLog {
  id: string;
  submission_id: string;
  raw_output: string;
}

export interface FullBuildReport {
  submission: Submission;
  reports: SubmissionReport[];
  tests: TestReport[];
  build_log?: BuildLog;
}

export interface AssignmentReport {
  assignment: Assignment;
  submissions: {
    submission: Submission;
    reports: SubmissionReport[];
  }[];
}

export const submissionApi = {
  submit: (assignmentId: string, data: FormData) =>
    api.post<Submission>(`/assignments/${assignmentId}/submit`, data, {
      headers: { 'Content-Type': 'multipart/form-data' },
    }),
  list: (assignmentId?: string) =>
    api.get<Submission[]>('/submissions', { params: assignmentId ? { assignment_id: assignmentId } : {} }),
  get: (id: string) => api.get<Submission>(`/submissions/${id}`),
  getReport: (id: string) => api.get<FullBuildReport>(`/submissions/${id}/report`),
  getAssignmentReport: (assignmentId: string) =>
    api.get<AssignmentReport>(`/assignments/${assignmentId}/report`),
};

export default api;
