const API_URL = 'http://localhost:8000';

export function getToken() {
  return localStorage.getItem('access_token');
}

export function setToken(token) {
  if (token) localStorage.setItem('access_token', token);
  else localStorage.removeItem('access_token');
}

export async function apiRequest(path, options = {}) {
  const token = getToken();
  const headers = {
    'Content-Type': 'application/json',
    ...(options.headers || {}),
  };
  if (token) headers['Authorization'] = `Bearer ${token}`;

  const response = await fetch(`${API_URL}${path}`, { ...options, headers });
  
  if (!response.ok) {
    const errorData = await response.json().catch(() => ({}));
    if (response.status === 401) {
      setToken(null);
      window.location.href = '/login';
    }
    throw new Error(errorData.detail || `Ошибка ${response.status}`);
  }
  
  if (response.status === 204) return null;
  return response.json();
}

export const api = {
  login: (data) => apiRequest('/login', { method: 'POST', body: JSON.stringify(data) }),
  register: (data) => apiRequest('/register', { method: 'POST', body: JSON.stringify(data) }),
  getMe: () => apiRequest('/me'),
  getChats: () => apiRequest('/chats'),
  getMessages: (chatId, offset = 0, limit = 50) => 
    apiRequest(`/chats/${chatId}/messages?offset=${offset}&limit=${limit}`),
  sendMessage: (chatId, content, replyToId = null) => 
    apiRequest(`/chats/${chatId}/messages`, { 
      method: 'POST', 
      body: JSON.stringify({ content, reply_to_id: replyToId }) 
    }),
  createPrivateChat: (username) => 
    apiRequest('/chats/private', { 
      method: 'POST', 
      body: JSON.stringify({ username }) 
    }),
};

export function logout() {
  setToken(null);
  localStorage.removeItem('user');
}

