import { useState, useEffect, useRef, useMemo } from 'react';
import ChatList from '../ChatList/ChatList';
import './Sidebar.css';
import { useAuth } from '../../context/AuthContext';
import AvatarCropper from '../AvatarCropper/AvatarCropper';

function AddChatIcon() {
  return (
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" />
      <circle cx="9" cy="7" r="4" />
      <path d="M23 21v-2a4 4 0 0 0-3-3.87" />
      <path d="M16 3.13a4 4 0 0 1 0 7.75" />
      <line x1="20" y1="8" x2="20" y2="14" />
      <line x1="23" y1="11" x2="17" y2="11" />
    </svg>
  );
}

function CameraIcon() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <path d="M23 19a2 2 0 0 1-2 2H3a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h4l2-3h6l2 3h4a2 2 0 0 1 2 2z" />
      <circle cx="12" cy="13" r="4" />
    </svg>
  );
}

function SearchResults({ query, onSelectUser }) {
  const [users, setUsers] = useState([]);

  useEffect(() => {
    if (!query.trim()) {
      setUsers([]);
      return;
    }

    const token = localStorage.getItem('access_token');
    const controller = new AbortController();

    const timeoutId = setTimeout(async () => {
      try {
        const res = await fetch(
          `http://localhost:8000/users/search?query=${encodeURIComponent(query)}`,
          {
            headers: { 'Authorization': `Bearer ${token}` },
            signal: controller.signal,
          }
        );
        if (res.ok) {
          const data = await res.json();
          setUsers(data);
        }
      } catch (err) {
        if (err.name !== 'AbortError') {
          console.error('Search error:', err);
        }
      }
    }, 500);

    return () => {
      clearTimeout(timeoutId);
      controller.abort();
    };
  }, [query]);

  if (users.length === 0 && query.trim()) {
    return <div className="search-empty">Никого не найдено</div>;
  }

  return (
    <div className="search-results">
      {users.map(user => (
        <div
          key={user.user_id}
          className="search-result-item"
          onClick={() => onSelectUser(user)}
        >
          <div className="search-result-avatar">
            {user.first_name?.[0] || user.username?.[0] || '?'}
          </div>
          <div className="search-result-info">
            <div className="search-result-name">
              {user.first_name} {user.last_name}
            </div>
            <div className="search-result-username">@{user.username}</div>
          </div>
        </div>
      ))}
    </div>
  );
}

function CreateGroupModal({ onClose, onCreate, availableUsers }) {
  const [chatName, setChatName] = useState('');
  const [selectedIds, setSelectedIds] = useState([]);
  const [avatarPreview, setAvatarPreview] = useState(null);
  const [avatarFile, setAvatarFile] = useState(null);
  const [cropperSrc, setCropperSrc] = useState(null);

  const fileInputRef = useRef(null);
  const previewUrlRef = useRef(null);
  const cropperSrcRef = useRef(null);

  useEffect(() => {
    return () => {
      if (previewUrlRef.current) URL.revokeObjectURL(previewUrlRef.current);
      if (cropperSrcRef.current) URL.revokeObjectURL(cropperSrcRef.current);
    };
  }, []);

  const closeCropper = () => {
    if (cropperSrcRef.current) URL.revokeObjectURL(cropperSrcRef.current);
    cropperSrcRef.current = null;
    setCropperSrc(null);
  };

  const handleAvatarChange = (e) => {
    const file = e.target.files?.[0];
    e.target.value = '';
    if (!file || !file.type.startsWith('image/')) return;

    if (cropperSrcRef.current) URL.revokeObjectURL(cropperSrcRef.current);
    const url = URL.createObjectURL(file);
    cropperSrcRef.current = url;
    setCropperSrc(url);
  };

  const handleCropSave = (file, previewUrl) => {
    if (previewUrlRef.current) URL.revokeObjectURL(previewUrlRef.current);
    previewUrlRef.current = previewUrl;
    setAvatarPreview(previewUrl);
    setAvatarFile(file);
    closeCropper();
  };

  const toggleUser = (id) => {
    setSelectedIds(prev =>
      prev.includes(id) ? prev.filter(x => x !== id) : [...prev, id]
    );
  };

  const handleCreate = () => {
    if (!chatName.trim() || selectedIds.length === 0) return;
    onCreate({ title: chatName, user_ids: selectedIds, avatar: avatarFile });
  };

  return (
    <>
      <div className="create-chat-overlay" onClick={onClose}>
        <div className="create-chat-modal" onClick={e => e.stopPropagation()}>
          <button
            type="button"
            className="create-chat-close"
            aria-label="Закрыть"
            onClick={onClose}
          >
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round">
              <line x1="18" y1="6" x2="6" y2="18" />
              <line x1="6" y1="6" x2="18" y2="18" />
            </svg>
          </button>

          <h2 className="create-chat-title">Новая группа</h2>

          <label className={`create-chat-avatar ${avatarPreview ? 'has-image' : ''}`} title="Загрузить фото">
            <input
              ref={fileInputRef}
              type="file"
              accept="image/*"
              className="create-chat-avatar-input"
              onChange={handleAvatarChange}
            />
            {avatarPreview && (
              <img src={avatarPreview} alt="Аватар группы" className="create-chat-avatar-img" />
            )}
            <span className="create-chat-avatar-badge">
              <CameraIcon />
            </span>
          </label>

          <input
            type="text"
            className="create-chat-name-input"
            placeholder="Название группы"
            value={chatName}
            onChange={e => setChatName(e.target.value)}
          />

          <div className="create-chat-participants-wrapper">
            <div className="create-chat-participants">
              {availableUsers.length === 0 ? (
                <div className="create-chat-empty">Нет пользователей с личным чатом</div>
              ) : (
                availableUsers.map(user => {
                  const isSelected = selectedIds.includes(user.user_id);
                  return (
                    <div
                      key={user.user_id}
                      className={`create-chat-participant ${isSelected ? 'selected' : ''}`}
                      onClick={() => toggleUser(user.user_id)}
                    >
                      <div className={`create-chat-participant-dot ${isSelected ? 'visible' : ''}`} />
                      <div className="create-chat-participant-avatar">
                        {user.first_name?.[0] || user.username?.[0] || '?'}
                      </div>
                      <div className="create-chat-participant-info">
                        <div className="create-chat-participant-name">
                          {user.first_name} {user.last_name}
                        </div>
                        <div className="create-chat-participant-status">@{user.username}</div>
                      </div>
                    </div>
                  );
                })
              )}
            </div>

            <button
              type="button"
              className="create-chat-create"
              onClick={handleCreate}
              disabled={!chatName.trim() || selectedIds.length === 0}
            >
              Создать
            </button>
          </div>
        </div>
      </div>

      {cropperSrc && (
        <AvatarCropper
          src={cropperSrc}
          onCancel={closeCropper}
          onSave={handleCropSave}
        />
      )}
    </>
  );
}

function Sidebar({ activeChatId, onSelectChat }) {
  const { chats, setChats } = useAuth();
  const [creating, setCreating] = useState(false);
  const [searchQuery, setSearchQuery] = useState('');
  const [showCreateModal, setShowCreateModal] = useState(false);

  const groupCandidates = useMemo(() => {
    return chats
      .filter(c => c.type === 'private')
      .map(c => ({
        user_id: c.other_user_id ?? c.id,
        first_name: c.other_first_name || c.name || '',
        last_name: c.other_last_name || '',
        username: c.other_username || '',
      }));
  }, [chats]);

  const handleSelectUser = async (user) => {
    if (creating) return;

    const existingChat = chats.find(c =>
      c.type === 'private' && c.name === `${user.first_name} ${user.last_name}`.trim()
    );

    if (existingChat) {
      onSelectChat(existingChat.id, existingChat);
      setSearchQuery('');
      return;
    }

    setCreating(true);
    const token = localStorage.getItem('access_token');

    try {
      const res = await fetch('http://localhost:8000/chats/private', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${token}`,
        },
        body: JSON.stringify({ username: user.username }),
      });

      if (!res.ok) throw new Error('Не удалось создать чат');

      const newChat = await res.json();
      const mapped = {
        id: newChat.chat_id,
        name: newChat.title,
        username: 'Личный чат',
        message: 'Нет сообщений',
        type: newChat.type,
        participants_count: newChat.participants_count,
        avatar: newChat.other_avatar_url || '',
      };

      setChats(prev => {
        const exists = prev.find(c => c.id === mapped.id);
        if (exists) return prev;
        return [mapped, ...prev];
      });

      onSelectChat(newChat.chat_id, mapped);
      setSearchQuery('');
    } catch (err) {
      console.error('Create private chat error:', err);
    } finally {
      setCreating(false);
    }
  };

  const handleCreateGroup = async (groupData) => {
    const token = localStorage.getItem('access_token');
    try {
      const formData = new FormData();
      formData.append('title', groupData.title);
      groupData.user_ids.forEach(id => formData.append('user_ids', id));
      if (groupData.avatar) formData.append('avatar', groupData.avatar);

      const res = await fetch('http://localhost:8000/chats/group', {
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${token}`,
        },
        body: formData,
      });

      if (!res.ok) throw new Error('Не удалось создать группу');

      const newChat = await res.json();
      const mapped = {
        id: newChat.chat_id,
        name: newChat.title,
        username: `Группа · ${newChat.participants_count}`,
        message: 'Группа создана',
        type: newChat.type,
        participants_count: newChat.participants_count,
        avatar: newChat.avatar_url || '',
      };

      setChats(prev => {
        const exists = prev.find(c => c.id === mapped.id);
        if (exists) return prev;
        return [mapped, ...prev];
      });

      onSelectChat(newChat.chat_id, mapped);
      setShowCreateModal(false);
    } catch (err) {
      console.error('Create group chat error:', err);
    }
  };

  const handleDeleteChat = async (chat) => {
    const confirmMsg = chat.type === 'group'
      ? `Выйти из группы «${chat.name}»?`
      : `Удалить чат с «${chat.name}»?`;
    if (!window.confirm(confirmMsg)) return;

    const token = localStorage.getItem('access_token');
    try {
      const res = await fetch(`http://localhost:8000/chats/${chat.id}`, {
        method: 'DELETE',
        headers: { 'Authorization': `Bearer ${token}` },
      });
      if (!res.ok) throw new Error('Не удалось удалить чат');

      setChats(prev => prev.filter(c => c.id !== chat.id));
      if (activeChatId === chat.id) {
        onSelectChat(null, null);
      }
    } catch (err) {
      console.error('Delete chat error:', err);
    }
  };

  return (
    <aside className="sidebar">
      <div className="sidebar-header">
        <div className="sidebar-header-row">
          <input
            type="text"
            className="sidebar-search"
            placeholder="Search"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
          />
          <button
            type="button"
            className="sidebar-create-btn"
            aria-label="Создать чат"
            onClick={() => setShowCreateModal(true)}
          >
            <AddChatIcon />
          </button>
        </div>
      </div>

      <div className="sidebar-content">
        {searchQuery ? (
          <SearchResults
            query={searchQuery}
            onSelectUser={handleSelectUser}
          />
        ) : (
          <ChatList
            chats={chats}
            activeChatId={activeChatId}
            onSelectChat={onSelectChat}
            onDeleteChat={handleDeleteChat}
          />
        )}
      </div>

      {showCreateModal && (
        <CreateGroupModal
          onClose={() => setShowCreateModal(false)}
          onCreate={handleCreateGroup}
          availableUsers={groupCandidates}
        />
      )}
    </aside>
  );
}

export default Sidebar;