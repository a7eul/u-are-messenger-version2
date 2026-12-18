import { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import NarrowPanel from '../../components/NarrowPanel/NarrowPanel';
import { useAuth } from '../../context/AuthContext';
import './SettingsPage.css';

const SECTIONS = [
  { id: 'profile', label: 'Профиль' },
  { id: 'theme', label: 'Тема оформления' },
];

const THEMES = [
  {
    id: 'light',
    label: 'Светлая',
    preview: { bg: '#F0F2F5', card: '#E8EAF0', accent: '#5B4A8A', text: '#1F2937' },
  },
  {
    id: 'purple',
    label: 'Фиолетовая',
    preview: { bg: '#61598C', card: '#352A5B', accent: '#EAEBFF', text: '#FFFFFF' },
  },
  {
    id: 'dark',
    label: 'Тёмная',
    preview: { bg: '#1E1F22', card: '#313338', accent: '#5865F2', text: '#F2F3F5' },
  },
];

function SettingsPage() {
  const navigate = useNavigate();
  const { currentUser } = useAuth();
  const [activeSection, setActiveSection] = useState('profile');
  const [currentTheme, setCurrentTheme] = useState(
    () => localStorage.getItem('theme') || 'purple'
  );

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', currentTheme);
  }, [currentTheme]);

  const handleThemeChange = async (themeId) => {
    setCurrentTheme(themeId);
    localStorage.setItem('theme', themeId);
    document.documentElement.setAttribute('data-theme', themeId);

    const token = localStorage.getItem('access_token');
    try {
      await fetch('http://localhost:8000/me', {
        method: 'PATCH',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${token}`,
        },
        body: JSON.stringify({ theme: themeId }),
      });
    } catch (err) {
      console.error('Failed to save theme:', err);
    }
  };

  const [passwordForm, setPasswordForm] = useState({
    current: '',
    new: '',
    confirm: '',
  });
  const [passwordError, setPasswordError] = useState('');
  const [passwordSuccess, setPasswordSuccess] = useState('');
  const [saving, setSaving] = useState(false);

  const setPwd = (key) => (e) => {
    setPasswordForm((prev) => ({ ...prev, [key]: e.target.value }));
    setPasswordError('');
    setPasswordSuccess('');
  };

  const handleChangePassword = async () => {
    const { current, new: newPwd, confirm } = passwordForm;
    
    if (!current || !newPwd || !confirm) {
      setPasswordError('Заполните все поля');
      return;
    }
    if (newPwd.length < 6) {
      setPasswordError('Новый пароль должен быть не короче 6 символов');
      return;
    }
    if (newPwd !== confirm) {
      setPasswordError('Новый пароль и подтверждение не совпадают');
      return;
    }
    if (current === newPwd) {
      setPasswordError('Новый пароль не должен совпадать с текущим');
      return;
    }
  
    setSaving(true);
    setPasswordError('');
    setPasswordSuccess('');
  
    try {
      const token = localStorage.getItem('access_token');
      const res = await fetch('http://localhost:8000/me/password', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${token}`,
        },
        body: JSON.stringify({
          current_password: current,
          new_password: newPwd,
        }),
      });
    
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        throw new Error(data.detail || 'Ошибка смены пароля');
      }
    
      setPasswordSuccess('Пароль успешно изменён');
      setPasswordForm({ current: '', new: '', confirm: '' });
    } catch (err) {
      setPasswordError(err.message || 'Ошибка смены пароля');
    } finally {
      setSaving(false);
    }
  };

  const renderContent = () => {
    switch (activeSection) {
      case 'profile':
        return (
          <div className="settings-content">
            <h2 className="settings-section-title">Профиль</h2>

            <button
              type="button"
              className="settings-button settings-button--primary"
              onClick={() => navigate('/profile')}
            >
              Перейти к профилю
            </button>

            <div className="settings-divider" />

            <h3 className="settings-subtitle">Сменить пароль</h3>

            <div className="password-form">
              <div className="password-field">
                <label className="password-label">Текущий пароль</label>
                <input
                  type="password"
                  className="password-input"
                  placeholder="Введите текущий пароль"
                  value={passwordForm.current}
                  onChange={setPwd('current')}
                  autoComplete="current-password"
                />
              </div>

              <div className="password-field">
                <label className="password-label">Новый пароль</label>
                <input
                  type="password"
                  className="password-input"
                  placeholder="Минимум 6 символов"
                  value={passwordForm.new}
                  onChange={setPwd('new')}
                  autoComplete="new-password"
                />
              </div>

              <div className="password-field">
                <label className="password-label">Повторите новый пароль</label>
                <input
                  type="password"
                  className="password-input"
                  placeholder="Повторите новый пароль"
                  value={passwordForm.confirm}
                  onChange={setPwd('confirm')}
                  autoComplete="new-password"
                />
              </div>

              {passwordError && (
                <div className="password-message password-message--error">
                  {passwordError}
                </div>
              )}
              {passwordSuccess && (
                <div className="password-message password-message--success">
                  {passwordSuccess}
                </div>
              )}

              <button
                type="button"
                className="settings-button settings-button--accent"
                onClick={handleChangePassword}
                disabled={saving}
              >
                {saving ? 'Сохранение...' : 'Сменить пароль'}
              </button>
            </div>
          </div>
        );

      case 'theme':
        return (
          <div className="settings-content">
            <h2 className="settings-section-title">Тема оформления</h2>

            <div className="theme-grid">
              {THEMES.map((theme) => {
                const isActive = currentTheme === theme.id;
                return (
                  <button
                    key={theme.id}
                    type="button"
                    className={`theme-card ${isActive ? 'active' : ''}`}
                    onClick={() => handleThemeChange(theme.id)}
                  >
                    <div className="theme-preview">
                      <div
                        className="theme-preview-bg"
                        style={{ backgroundColor: theme.preview.bg }}
                      />
                      <div
                        className="theme-preview-card"
                        style={{ backgroundColor: theme.preview.card }}
                      />
                      <div
                        className="theme-preview-accent"
                        style={{ backgroundColor: theme.preview.accent }}
                      />
                    </div>
                    <span className="theme-label">{theme.label}</span>
                    {isActive && (
                      <div className="theme-check">✓</div>
                    )}
                  </button>
                );
              })}
            </div>
          </div>
        );

      default:
        return null;
    }
  };

  return (
    <div className="settings-page">
      <header className="settings-header" />
      <NarrowPanel />

      <main className="settings-main">
        <aside className="settings-sidebar">
          {SECTIONS.map((section) => (
            <button
              key={section.id}
              type="button"
              className={`settings-sidebar-item ${
                activeSection === section.id ? 'active' : ''
              }`}
              onClick={() => setActiveSection(section.id)}
            >
              <span className="settings-sidebar-label">{section.label}</span>
            </button>
          ))}
        </aside>

        <section className="settings-content-area">
          {renderContent()}
        </section>
      </main>
    </div>
  );
}

export default SettingsPage;