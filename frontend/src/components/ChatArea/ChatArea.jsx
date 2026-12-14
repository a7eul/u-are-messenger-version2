import { useState, useEffect, useRef } from 'react';
import Message from '../Message/Message';
import MessageInput from '../MessageInput/MessageInput';
import { useAuth } from '../../context/AuthContext';
import './ChatArea.css';

function ChatArea({ chat, chatId, currentUser }) {
  const { messagesByChatId, addMessage, replaceMessage, updateChatPreview } = useAuth();
  const [loading, setLoading] = useState(false);
  const [showInfo, setShowInfo] = useState(false);
  const [otherUser, setOtherUser] = useState(null);
  const [members, setMembers] = useState([]);
  const [participantsLoaded, setParticipantsLoaded] = useState(false);
  const [replyTo, setReplyTo] = useState(null);
  const [localMessages, setLocalMessages] = useState([]);
  const scrollRef = useRef(null);

  const myId = String(currentUser?.user_id ?? currentUser?.id ?? '');

  useEffect(() => {
    if (chatId) {
      const msgs = messagesByChatId[chatId] || [];
      setLocalMessages([...msgs]);
    } else {
      setLocalMessages([]);
    }
  }, [chatId, messagesByChatId]);

  useEffect(() => {
    if (chatId && localMessages.length > 0) {
      setTimeout(() => {
        scrollRef.current?.scrollTo({ top: scrollRef.current.scrollHeight });
      }, 50);
    }
  }, [chatId, localMessages.length]);

  useEffect(() => {
    setParticipantsLoaded(false);
    setMembers([]);
    setOtherUser(null);
  }, [chatId]);

  const loadParticipants = async () => {
    if (participantsLoaded || !chatId) return;
    const token = localStorage.getItem('access_token');

    try {
      const res = await fetch(`http://localhost:8000/chats/${chatId}/participants`, {
        headers: { 'Authorization': `Bearer ${token}` },
      });
      if (!res.ok) throw new Error('Не удалось загрузить участников');
      const list = await res.json();

      const norm = list.map((src) => ({
        id: String(src.user_id ?? ''),
        name: [src.first_name, src.last_name].filter(Boolean).join(' ') || src.username || 'Пользователь',
        username: src.username || '',
        birth_date: src.birth_date || '',
        about: src.about || '',
        avatar_url: src.avatar_url || '',
      }));

      setMembers(norm);
      if (chat?.type === 'private') {
        setOtherUser(norm.find((u) => u.id !== myId) || null);
      } else {
        setOtherUser(null);
      }
      setParticipantsLoaded(true);
    } catch (err) {
      console.error('Participants load error:', err);
    }
  };

  const handleInfoOpen = () => {
    setShowInfo(true);
    loadParticipants();
  };

  const handleReply = (msg) => {
    setReplyTo({
      message_id: msg.message_id,
      sender: { username: msg.sender?.username, user_id: msg.sender?.user_id, avatar: msg.sender?.avatar },
      content: msg.content,
    });
  };

  const handleCancelReply = () => {
    setReplyTo(null);
  };

  const handleAvatarClick = async (userId) => {
    if (!userId) return;
    console.log('handleAvatarClick user_id:', userId);

    if (!participantsLoaded) {
      await loadParticipants();
    }

    const found = members.find(m => String(m.id) === String(userId));
    if (found) {
      setOtherUser(found);
      setShowInfo(true);
      return;
    }

    const token = localStorage.getItem('access_token');
    try {
      const res = await fetch(`http://localhost:8000/users/${userId}`, {
        headers: { 'Authorization': `Bearer ${token}` },
      });
      if (res.ok) {
        const u = await res.json();
        const profile = {
          id: String(u.user_id),
          name: `${u.first_name || ''} ${u.last_name || ''}`.trim() || u.username,
          username: u.username,
          birth_date: u.birth_date || '',
          about: u.about || '',
          avatar_url: u.avatar_url || '',
        };
        setOtherUser(profile);
        setShowInfo(true);
      }
    } catch (err) {
      console.error('Profile load error:', err);
    }
  };

  const handleSend = async (content, file) => {
    if ((!content?.trim() && !file) || !chatId) return;
    const token = localStorage.getItem('access_token');
    
    const tempId = `temp-${Date.now()}`;
    let fileId = null;
    let fileUrl = null;
    let fileName = null;
    
    if (file) {
      try {
        const formData = new FormData();
        formData.append('file', file);
        const fileRes = await fetch('http://localhost:8000/files/upload', {
          method: 'POST',
          headers: { 'Authorization': `Bearer ${token}` },
          body: formData,
        });
        if (fileRes.ok) {
          const fileData = await fileRes.json();
          fileId = fileData.file_id;
          fileUrl = fileData.file_url;
          fileName = fileData.file_name;
        }
      } catch (err) {
        console.error('File upload error:', err);
      }
    }
    
    const tempMsg = {
      message_id: tempId,
      sender: { username: currentUser?.username || 'You', user_id: currentUser?.user_id ?? currentUser?.id, avatar: currentUser?.avatar_url || '' }, 
      created_at: new Date().toISOString(),
      content,
      file_id: fileId,
      file_url: fileUrl,
      file_name: fileName,
      reply_to: replyTo ? { sender: { username: replyTo.sender?.username, user_id: replyTo.sender?.user_id, avatar: replyTo.sender?.avatar }, content: replyTo.content } : null,
      grouped: false,
      is_deleted: false,
    };
    
    addMessage(chatId, tempMsg);
    updateChatPreview(chatId, tempMsg);
    setLocalMessages(prev => [...prev, tempMsg]);
    setTimeout(() => {
      scrollRef.current?.scrollTo({ top: scrollRef.current.scrollHeight });
    }, 50);
    
    try {
      const res = await fetch(`http://localhost:8000/chats/${chatId}/messages`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${token}`,
        },
        body: JSON.stringify({ 
          content: content || '',
          reply_to_id: replyTo ? replyTo.message_id : null,
          file_id: fileId,
        }),
      });
      
      if (res.ok) {
        const newMsg = await res.json();
        const realMsg = {
          message_id: newMsg.message_id,
          sender: { username: newMsg.sender_name, user_id: newMsg.sender_id, avatar: newMsg.sender_avatar_url || '' },
          created_at: newMsg.created_at,
          content: newMsg.content,
          file_id: newMsg.file_id,
          file_url: newMsg.file_url,
          file_name: newMsg.file_name,
          reply_to: newMsg.reply_to ? {
            sender: { username: newMsg.reply_to.sender_name, avatar: newMsg.reply_to.sender_avatar || '' },
            content: newMsg.reply_to.content,
          } : null,
          grouped: false,
          is_deleted: false,
        };
        replaceMessage(chatId, tempId, realMsg);
        updateChatPreview(chatId, realMsg);
        setLocalMessages(prev => prev.map(m => m.message_id === tempId ? realMsg : m));
        setReplyTo(null);
      }
    } catch (err) {
      console.error('Send error:', err);
    }
  };

  const handleDeleteMessage = async (messageId) => {
  if (!window.confirm('Удалить сообщение?')) return;
  const token = localStorage.getItem('access_token');
  try {
    const res = await fetch(`http://localhost:8000/messages/${messageId}`, {
      method: 'DELETE',
      headers: { 'Authorization': `Bearer ${token}` },
    });
    if (res.ok) {
      const newLocal = localMessages.filter(m => m.message_id !== messageId);
      setLocalMessages(newLocal);
      const newCtx = { ...messagesByChatId };
      newCtx[chatId] = newLocal;
      setMessagesByChatId(newCtx);
    }
  } catch (err) {
    console.error('Delete message error:', err);
  }
};

const handleEditMessage = async ({ message_id, content }) => {
  const newContent = window.prompt('Редактировать сообщение:', content);
  if (!newContent || newContent === content) return;
  const token = localStorage.getItem('access_token');
  try {
    const res = await fetch(`http://localhost:8000/messages/${message_id}`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token}`,
      },
      body: JSON.stringify({ content: newContent }),
    });
    if (res.ok) {
      const newLocal = localMessages.map(m =>
        m.message_id === message_id ? { ...m, content: newContent } : m
      );
      setLocalMessages(newLocal);
      const newCtx = { ...messagesByChatId };
      newCtx[chatId] = newLocal;
      setMessagesByChatId(newCtx);
    }
  } catch (err) {
    console.error('Edit message error:', err);
  }
};

  const chatTitle = chat?.name || 'Чат';
  const chatType = chat?.type || 'group';
  const participantsCount = chat?.participants_count || 0;
  const isPrivate = chatType === 'private';

  if (!chatId) {
    return (
      <div className="chat-area">
        <div className="chat-area__empty">Выберите чат</div>
      </div>
    );
  }

  return (
    <div className="chat-area">
      <div className="chat-area-header">
        <button
          type="button"
          className="chat-area-title chat-area-title--clickable"
          onClick={handleInfoOpen}
        >
          {chatTitle}
        </button>
        <div className="chat-area-subtitle">
          {isPrivate ? 'Личный чат' : `${participantsCount} участников`}
        </div>
      </div>

      <div className="messages-container" ref={scrollRef}>
        {localMessages.length === 0 ? (
          <div className="messages-empty">Нет сообщений</div>
        ) : (
          localMessages.map((msg) => (
            <Message 
              key={msg.message_id} 
              {...msg} 
              onReply={handleReply}
              onAvatarClick={handleAvatarClick}
              isOwn={String(msg.sender?.user_id ?? '') === myId}
              onDelete={handleDeleteMessage}
              onEdit={handleEditMessage}
            />
          ))
        )}
      </div>

      <MessageInput 
        onSend={handleSend}
        replyTo={replyTo}
        onCancelReply={handleCancelReply}
      />

      {showInfo && (
        <div className="info-overlay" onClick={() => setShowInfo(false)}>
          <aside className="info-panel" onClick={(e) => e.stopPropagation()}>
            <button
              type="button"
              className="info-close"
              aria-label="Закрыть"
              onClick={() => setShowInfo(false)}
            >
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round">
                <line x1="18" y1="6" x2="6" y2="18" />
                <line x1="6" y1="6" x2="18" y2="18" />
              </svg>
            </button>

            {isPrivate ? (
              <>
                <div className="info-avatar-large">
                  {otherUser?.avatar_url ? (
                    <img src={otherUser.avatar_url} alt="Аватар" className="info-avatar-img" />
                  ) : (
                    <span className="info-avatar-initial">
                      {(otherUser?.name || chatTitle)?.[0] || '?'}
                    </span>
                  )}
                </div>

                <h3 className="info-name-large">{otherUser?.name || chatTitle}</h3>

                <div className="info-fields">
                  <div className="info-field">
                    <span className="info-field-label">имя пользователя</span>
                    <span className="info-field-value">{otherUser?.username || '—'}</span>
                  </div>
                  <div className="info-field">
                    <span className="info-field-label">день рождения</span>
                    <span className="info-field-value">
                      {otherUser?.birth_date
                        ? new Date(otherUser.birth_date).toLocaleDateString('ru-RU')
                        : '—'}
                    </span>
                  </div>
                  <div className="info-field">
                    <span className="info-field-label">о себе</span>
                    <span className="info-field-value">{otherUser?.about || '—'}</span>
                  </div>
                </div>
              </>
            ) : (
              <>
                <div className="info-avatar">{chatTitle?.[0] || '?'}</div>
                <h3 className="info-name">{chatTitle}</h3>

                <div className="info-members">
                  <div className="info-members-title">{participantsCount} участников</div>
                  {members.map((m) => (
                    <div key={m.id} className="info-member">
                      <div className="info-member-avatar">{m.name?.[0] || '?'}</div>
                      <div className="info-member-info">
                        <div className="info-member-name">{m.name}</div>
                        <div className="info-member-username">{m.username || ''}</div>
                      </div>
                    </div>
                  ))}
                </div>
              </>
            )}
          </aside>
        </div>
      )}
    </div>
  );
}

export default ChatArea;