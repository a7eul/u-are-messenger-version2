import { createContext, useContext, useState, useEffect } from 'react';

const AuthContext = createContext(null);

export function AuthProvider({ children }) {
  const [currentUser, setCurrentUser] = useState(null);
  const [chats, setChats] = useState([]);
  const [messagesByChatId, setMessagesByChatId] = useState({});
  const [loading, setLoading] = useState(true);
  const [token, setToken] = useState(() => localStorage.getItem('access_token'));

  const loadAllData = async () => {
    if (!token) {
      setCurrentUser(null);
      setChats([]);
      setMessagesByChatId({});
      setLoading(false);
      return;
    }

    setLoading(true);
    try {
      const [meRes, chatsRes] = await Promise.all([
        fetch('http://localhost:8000/me', { headers: { 'Authorization': `Bearer ${token}` } }),
        fetch('http://localhost:8000/chats', { headers: { 'Authorization': `Bearer ${token}` } }),
      ]);

      if (!meRes.ok || !chatsRes.ok) throw new Error('Ошибка загрузки');

      const user = await meRes.json();
      setCurrentUser(user);

      const chatsData = await chatsRes.json();
      const uniqueChats = chatsData.filter(
        (chat, index, self) => index === self.findIndex(c => c.chat_id === chat.chat_id)
      );

      const mappedChats = uniqueChats.map(chat => ({
        id: chat.chat_id,
        name: chat.title || 'Без названия',
        username: chat.type === 'private' ? 'Личный чат' : `Группа · ${chat.participants_count}`,
        message: 'Нет сообщений',
        type: chat.type,
        participants_count: chat.participants_count,
        created_at: chat.created_at,
      }));
      setChats(mappedChats);
      setMessagesByChatId({});
    } catch (err) {
      console.error('AuthContext load error:', err);
      localStorage.removeItem('access_token');
      setToken(null);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadAllData();
  }, [token]); // ← перезагружаем при смене токена

  const login = (newToken) => {
    localStorage.setItem('access_token', newToken);
    setToken(newToken);
  };

  const logout = () => {
    localStorage.removeItem('access_token');
    setToken(null);
  };

  const addMessage = (chatId, message) => {
    setMessagesByChatId(prev => ({
      ...prev,
      [chatId]: [...(prev[chatId] || []), message],
    }));
  };

  const updateChatPreview = (chatId, msg) => {
    setChats(prev => {
      const idx = prev.findIndex(c => c.id === chatId);
      if (idx === -1) return prev;
      const updated = [...prev];
      updated[idx] = {
        ...updated[idx],
        message: `${msg.sender?.username || 'Вы'}: ${msg.content}`,
      };
      const [moved] = updated.splice(idx, 1);
      return [moved, ...updated];
    });
  };

  const replaceMessage = (chatId, tempId, realMessage) => {
    setMessagesByChatId(prev => {
      const messages = prev[chatId] || [];
      const idx = messages.findIndex(m => m.message_id === tempId);
      if (idx === -1) return prev;
      const newMessages = [...messages];
      newMessages[idx] = realMessage;
      return { ...prev, [chatId]: newMessages };
    });
  };

  const value = {
    currentUser,
    setCurrentUser,
    chats,
    setChats,
    messagesByChatId,
    addMessage,
    replaceMessage,
    updateChatPreview,
    loading,
    token,
    login,
    logout,
  };

  return (
    <AuthContext.Provider value={value}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth must be used inside AuthProvider');
  return ctx;
}