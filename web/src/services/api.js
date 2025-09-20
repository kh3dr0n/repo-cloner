import axios from 'axios';

const API_BASE_URL = '/api/v1';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

export const repoService = {
  async getRepositories() {
    const response = await api.get('/repos');
    return response.data.repositories || [];
  },

  async addRepository(repoData) {
    const response = await api.post('/repos', repoData);
    return response.data;
  },

  async removeRepository(id) {
    await api.delete(`/repos/${id}`);
  },

  async getRepository(id) {
    const response = await api.get(`/repos/${id}`);
    return response.data;
  },

  async triggerBackup(id) {
    const response = await api.post(`/repos/${id}/backup`);
    return response.data;
  },

  getDownloadUrl(id, format) {
    return `${API_BASE_URL}/repos/${id}/download/${format}`;
  },

  async downloadRepository(id, format) {
    const url = this.getDownloadUrl(id, format);
    const link = document.createElement('a');
    link.href = url;
    link.download = '';
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
  },
};

export const healthService = {
  async checkHealth() {
    const response = await api.get('/health', { baseURL: '' });
    return response.data;
  },
};