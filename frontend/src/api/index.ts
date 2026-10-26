import axios from 'axios';

const API_BASE_URL = 'http://localhost:8080/api/v1';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

export const adminApi = {
  getDashboard: () => api.get('/protected/admin/dashboard'),
  getSubjects: () => api.get('/protected/admin/subjects'),
  createSubject: (name: string) => api.post('/protected/admin/subjects', { name }),
  updateSubject: (id: number, name: string) => api.put(`/protected/admin/subjects/${id}`, { name }),
  deleteSubject: (id: number) => api.delete(`/protected/admin/subjects/${id}`),
  getUsers: (params: any) => api.get('/protected/admin/users', { params }),
  toggleUserStatus: (id: number) => api.patch(`/protected/admin/users/${id}/status`),
};

export default api;
