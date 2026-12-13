import { useState } from 'react';
import { useNavigate, useLocation } from 'react-router-dom';
import { useAuth } from '../../context/AuthContext';
import './NarrowPanel.css';

function ChatIcon() {
  return (
    <svg width="32" height="32" viewBox="0 0 24 24" fill="currentColor">
      <path d="M20 2H4C2.9 2 2 2.9 2 4V22L6 18H20C21.1 18 22 17.1 22 16V4C22 2.9 21.1 2 20 2Z" />
      <path d="M22 8C22 6.9 21.1 6 20 6H10C8.9 6 8 6.9 8 8V16C8 17.1 8.9 18 10 18H14L18 22V18H20C21.1 18 22 17.1 22 16V8Z" opacity="0.7" />
    </svg>
  );
}

function SettingsIcon() {
  return (
    <svg width="32" height="32" viewBox="0 0 24 24" fill="currentColor">
      <path d="M19.14 12.94c.04-.3.06-.61.06-.94 0-.32-.02-.64-.07-.94l2.03-1.58a.49.49 0 0 0 .12-.61l-1.92-3.32a.488.488 0 0 0-.59-.22l-2.39.96c-.5-.38-1.03-.7-1.62-.94l-.36-2.54a.484.484 0 0 0-.48-.41h-3.84c-.24 0-.43.17-.47.41l-.36 2.54c-.59.24-1.13.57-1.62.94l-2.39-.96c-.22-.08-.47 0-.59.22L2.74 8.87c-.12.21-.08.47.12.61l2.03 1.58c-.05.3-.07.62-.07.94s.02.64.07.94l-2.03 1.58a.49.49 0 0 0-.12.61l1.92 3.32c.12.22.37.29.59.22l2.39-.96c.5.38 1.03.7 1.62.94l.36 2.54c.05.24.24.41.48.41h3.84c.24 0-.44-.17-.47-.41l.36-2.54c.59-.24 1.13-.56 1.62-.94l2.39.96c.22.08.47 0 .59-.22l1.92-3.32c.12-.22.07-.47-.12-.61l-2.01-1.58zM12 15.6c-1.98 0-3.6-1.62-3.6-3.6s1.62-3.6 3.6-3.6 3.6 1.62 3.6 3.6-1.62 3.6-3.6 3.6z" />
    </svg>
  );
}

function NarrowPanel() {
  const navigate = useNavigate();
  const location = useLocation();
  const { currentUser } = useAuth();
  const [showSettingsModal, setShowSettingsModal] = useState(false);

  const userAvatar = currentUser?.avatar_url || null;
  const userInitial = (currentUser?.first_name?.[0] || currentUser?.username?.[0] || '?').toUpperCase();

  const isProfileActive = location.pathname === '/profile';
  const isChatActive = location.pathname === '/chat';

  return (
    <aside className="narrow-panel">
      <div className="narrow-container">
        <button
          className={`narrow-avatar ${isProfileActive ? 'active' : ''}`}
          type="button"
          aria-label="Профиль"
          onClick={() => navigate('/profile')}
        >
          {userAvatar ? (
            <img src={userAvatar} alt="Аватар" className="narrow-avatar-img" />
          ) : (
            <span className="narrow-avatar-text">{userInitial}</span>
          )}
        </button>

        <div className="narrow-divider" />

        <button
          className={`narrow-icon ${isChatActive ? 'active' : ''}`}
          type="button"
          aria-label="Чаты"
          onClick={() => navigate('/chat')}
        >
          <ChatIcon />
        </button>

        <div className="narrow-divider" />

        <button
          className="narrow-icon"
          type="button"
          aria-label="Настройки"
          onClick={() => setShowSettingsModal(true)}
        >
          <SettingsIcon />
        </button>
      </div>

      {showSettingsModal && (
        <div className="settings-overlay" onClick={() => setShowSettingsModal(false)}>
          <div className="settings-modal" onClick={e => e.stopPropagation()}>
            <button
              type="button"
              className="settings-close"
              aria-label="Закрыть"
              onClick={() => setShowSettingsModal(false)}
            >
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round">
                <line x1="18" y1="6" x2="6" y2="18" />
                <line x1="6" y1="6" x2="18" y2="18" />
              </svg>
            </button>
            <div className="settings-modal-icon">
              <SettingsIcon />
            </div>
            <h3 className="settings-modal-title">Настройки</h3>
            <p className="settings-modal-text">В разработке</p>
            <button
              type="button"
              className="settings-modal-close-btn"
              onClick={() => setShowSettingsModal(false)}
            >
              Понятно
            </button>
          </div>
        </div>
      )}
    </aside>
  );
}

export default NarrowPanel;