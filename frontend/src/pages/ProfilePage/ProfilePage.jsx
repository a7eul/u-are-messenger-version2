import { useState, useEffect, useRef } from 'react';
import { useNavigate } from 'react-router-dom';
import NarrowPanel from '../../components/NarrowPanel/NarrowPanel';
import AvatarCropper from '../../components/AvatarCropper/AvatarCropper';
import { useAuth } from '../../context/AuthContext';
import './ProfilePage.css';

function formatDate(isoDate) {
  if (!isoDate) return '';
  const d = new Date(isoDate);
  if (isNaN(d.getTime())) return isoDate;
  return d.toLocaleDateString('ru-RU', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  });
}

function EditableField({ label, value, onChange, editing, type = 'text', placeholder }) {
  if (!editing) {
    return (
      <div className="profile-field">
        <span className="profile-field-label">{label}</span>
        <span className={`profile-field-value ${!value ? 'profile-field-value--empty' : ''}`}>
          {value || '—'}
        </span>
      </div>
    );
  }

  const isTextarea = type === 'textarea';
  const Tag = isTextarea ? 'textarea' : 'input';

  return (
    <div className="profile-field">
      <span className="profile-field-label">{label}</span>
      <Tag
        className={isTextarea ? 'profile-field-textarea' : 'profile-field-input'}
        type={isTextarea ? undefined : type}
        value={value ?? ''}
        placeholder={placeholder || label}
        onChange={(e) => onChange(e.target.value)}
        rows={isTextarea ? 3 : undefined}
      />
    </div>
  );
}

function ProfilePage() {
  const navigate = useNavigate();
  const { currentUser, setCurrentUser, loading } = useAuth();
  const user = currentUser;

  const [editing, setEditing] = useState(false);
  const [saving, setSaving] = useState(false);
  const [form, setForm] = useState({
    first_name: '',
    last_name: '',
    username: '',
    email: '',
    birth_date: '',
    about: '',
  });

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

  useEffect(() => {
    if (!loading && !currentUser) {
      navigate('/login', { replace: true });
    }
  }, [loading, currentUser, navigate]);

  const setField = (key) => (val) => setForm((prev) => ({ ...prev, [key]: val }));

  const handleEdit = () => {
    setForm({
      first_name: user?.first_name || '',
      last_name: user?.last_name || '',
      username: user?.username || '',
      email: user?.email || '',
      birth_date: user?.birth_date || '',
      about: user?.about || '',
    });
    setAvatarPreview(null);
    setAvatarFile(null);
    setEditing(true);
  };

  const closeCropper = () => {
    if (cropperSrcRef.current) URL.revokeObjectURL(cropperSrcRef.current);
    cropperSrcRef.current = null;
    setCropperSrc(null);
  };

  const handleCancel = () => {
    closeCropper();
    if (previewUrlRef.current) URL.revokeObjectURL(previewUrlRef.current);
    previewUrlRef.current = null;
    setAvatarPreview(null);
    setAvatarFile(null);
    setEditing(false);
  };

  const handleSave = async () => {
    setSaving(true);
    const token = localStorage.getItem('access_token');

    try {
      let res;
      if (avatarFile) {
        const fd = new FormData();
        Object.entries(form).forEach(([k, v]) => fd.append(k, v));
        fd.append('avatar', avatarFile);
        res = await fetch('http://localhost:8000/me', {
          method: 'PATCH',
          headers: { Authorization: `Bearer ${token}` },
          body: fd,
        });
      } else {
        res = await fetch('http://localhost:8000/me', {
          method: 'PATCH',
          headers: {
            'Content-Type': 'application/json',
            Authorization: `Bearer ${token}`,
          },
          body: JSON.stringify(form),
        });
      }

      if (!res.ok) throw new Error('Не удалось сохранить изменения');

      const updated = await res.json();
      setCurrentUser((prev) => ({ ...prev, ...updated }));

      if (previewUrlRef.current) URL.revokeObjectURL(previewUrlRef.current);
      previewUrlRef.current = null;
      setAvatarPreview(null);
      setAvatarFile(null);
      setEditing(false);
    } catch (err) {
      console.error('Save profile error:', err);
    } finally {
      setSaving(false);
    }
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

  const handleLogout = () => {
    localStorage.removeItem('access_token');
    navigate('/login', { replace: true });
  };

  const avatarSrc = avatarPreview || user?.avatar_url;
  const initial = (user?.first_name?.[0] || user?.username?.[0] || '?').toUpperCase();

  if (loading) {
    return (
      <div className="profile-page">
        <header className="profile-header" />
        <NarrowPanel />
        <main className="profile-main">
          <div className="profile-loading">Загрузка профиля...</div>
        </main>
      </div>
    );
  }

  if (!user) return null;

  return (
    <div className="profile-page">
      <header className="profile-header" />
      <NarrowPanel />

      <main className="profile-main">
        <div className="profile-avatar-column">
          <label
            className={`profile-avatar ${editing ? 'editable' : ''}`}
            title={editing ? 'Изменить фото' : undefined}
            onClick={(e) => {
              if (!editing) e.preventDefault();
            }}
          >
            <input
              ref={fileInputRef}
              type="file"
              accept="image/*"
              className="profile-avatar-input"
              onChange={handleAvatarChange}
              disabled={!editing}
            />
            {avatarSrc ? (
              <img src={avatarSrc} alt="" className="profile-avatar-img" />
            ) : (
              <span className="profile-avatar-initial">{initial}</span>
            )}
          </label>

          {editing && (
            <button
              type="button"
              className="profile-button profile-button--dark"
              onClick={() => fileInputRef.current?.click()}
            >
              Изменить фото
            </button>
          )}
        </div>

        <div className="profile-data-column">
          <div className="profile-card">
            <h2 className="profile-card-title">Данные</h2>

            <div className="profile-row">
              <EditableField
                label="имя"
                value={editing ? form.first_name : user?.first_name}
                onChange={setField('first_name')}
                editing={editing}
                placeholder="Имя"
              />
              <EditableField
                label="фамилия"
                value={editing ? form.last_name : user?.last_name}
                onChange={setField('last_name')}
                editing={editing}
                placeholder="Фамилия"
              />
            </div>

            <EditableField
              label="имя пользователя"
              value={editing ? form.username : user?.username}
              onChange={setField('username')}
              editing={editing}
              placeholder="username"
            />
            <EditableField
              label="E-mail"
              value={editing ? form.email : user?.email}
              onChange={setField('email')}
              editing={editing}
              type="email"
              placeholder="mail@example.com"
            />
            <EditableField
              label="день рождения"
              value={editing ? form.birth_date : formatDate(user?.birth_date)}
              onChange={setField('birth_date')}
              editing={editing}
              type="date"
            />
            <EditableField
              label="о себе"
              value={editing ? form.about : user?.about}
              onChange={setField('about')}
              editing={editing}
              type="textarea"
              placeholder="Пара слов о себе"
            />
          </div>

          <div className="profile-actions">
            {editing ? (
              <>
                <button
                  type="button"
                  className="profile-button profile-button--dark"
                  onClick={handleSave}
                  disabled={saving}
                >
                  {saving ? 'Сохранение...' : 'Сохранить'}
                </button>
                <button
                  type="button"
                  className="profile-button profile-button--danger"
                  onClick={handleCancel}
                  disabled={saving}
                >
                  Отмена
                </button>
              </>
            ) : (
              <>
                <button
                  type="button"
                  className="profile-button profile-button--dark"
                  onClick={handleEdit}
                >
                  Редактировать данные
                </button>
                <button
                  type="button"
                  className="profile-button profile-button--danger"
                  onClick={handleLogout}
                >
                  Выйти
                </button>
              </>
            )}
          </div>
        </div>
      </main>

      {cropperSrc && (
        <AvatarCropper
          src={cropperSrc}
          onCancel={closeCropper}
          onSave={handleCropSave}
        />
      )}
    </div>
  );
}

export default ProfilePage;