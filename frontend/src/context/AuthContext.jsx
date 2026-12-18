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
          if (!meRes.ok || !chatsRes.ok) {
      if (meRes.status === 401 || meRes.status === 403) {
        localStorage.removeItem('access_token');
        setToken(null);
        return;
      }
        throw new Error(`Ошибка загрузки: /me=${meRes.status} /chats=${chatsRes.status}`);
      }

      const user = await meRes.json();
      setCurrentUser(user);

      if (user.theme) {
        localStorage.setItem('theme', user.theme);
        document.documentElement.setAttribute('data-theme', user.theme);
      }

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
        avatar: chat.other_avatar_url || chat.avatar_url || '',
        other_user_id: chat.other_user_id,
        other_first_name: chat.other_first_name || '',
        other_last_name: chat.other_last_name || '',
        other_username: chat.other_username || '',
      }));

      const messagesPromises = mappedChats.map(chat =>
        fetch(`http://localhost:8000/chats/${chat.id}/messages?limit=50`, {
          headers: { 'Authorization': `Bearer ${token}` },
        })
          .then(res => res.ok ? res.json() : [])
          .then(msgs => ({ chatId: chat.id, messages: msgs }))
          .catch(() => ({ chatId: chat.id, messages: [] }))
      );
      const messagesResults = await Promise.all(messagesPromises);

      const messagesMap = {};
      messagesResults.forEach(({ chatId, messages }) => {
        messagesMap[chatId] = messages.map(m => ({
          message_id: m.message_id,
          sender: { username: m.sender_name, user_id: m.sender_id, avatar: m.sender_avatar_url || '' },
          reply_to: m.reply_to ? { sender: { username: m.reply_to.sender_name, avatar: m.reply_to.sender_avatar || '' }, content: m.reply_to.content } : null,
          created_at: m.created_at,
          content: m.content,
          file_id: m.file_id,
          file_url: m.file_url || '',
          file_name: m.file_name || '',
          grouped: false,
          is_deleted: m.is_deleted,
        })).reverse();
      });

      const chatsWithPreview = mappedChats.map(chat => {
        const arr = messagesMap[chat.id] || [];
        const last = arr[arr.length - 1];
        return {
          ...chat,
          message: last ? `${last.sender?.username || last.sender?.name || 'Вы'}: ${last.content}` : 'Нет сообщений',
        };
      });

      setChats(chatsWithPreview);
      setMessagesByChatId(messagesMap);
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
  }, [token]);

  useEffect(() => {
    if (!token) return;
    const ws = new WebSocket(`ws://localhost:8000/ws?token=${encodeURIComponent(token)}`);

    ws.onmessage = (event) => {
      let data;
      try { data = JSON.parse(event.data); } catch { return; }
      if (data.type !== 'new_message') return;

      const m = data.message;
      if (String(m.sender_id) === String(currentUser?.user_id)) return;

      const mapped = {
        message_id: m.message_id,
        sender: { username: m.sender_name, user_id: m.sender_id, avatar: m.sender_avatar_url || '' },
        reply_to: m.reply_to ? { sender: { username: m.reply_to.sender_name, avatar: m.reply_to.sender_avatar || '' }, content: m.reply_to.content } : null,
        created_at: m.created_at,
        content: m.content,
        file_id: m.file_id,
        file_url: m.file_url || '',
        file_name: m.file_name || '',
        grouped: false,
        is_deleted: m.is_deleted,
      };
      setMessagesByChatId(prev => {
        const list = prev[data.chat_id] || [];
        if (list.some(x => x.message_id === mapped.message_id)) return prev;
        return { ...prev, [data.chat_id]: [...list, mapped] };
      });
    };

    return () => ws.close();
  }, [token, currentUser?.user_id]);
  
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
      const name = msg.sender?.username || msg.sender?.name || 'Вы';
      const preview = msg.content ? `${name}: ${msg.content}` : name;
      const updated = [...prev];
      updated[idx] = { ...updated[idx], message: preview };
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

  const updateMessageContent = (chatId, messageId, content) => {
    setMessagesByChatId(prev => {
      const list = prev[chatId] || [];
      return { ...prev, [chatId]: list.map(m => m.message_id === messageId ? { ...m, content } : m) };
    });
  };

  const removeMessage = (chatId, messageId) => {
    setMessagesByChatId(prev => {
      const list = prev[chatId] || [];
      return { ...prev, [chatId]: list.filter(m => m.message_id !== messageId) };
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
    updateMessageContent,
    removeMessage,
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