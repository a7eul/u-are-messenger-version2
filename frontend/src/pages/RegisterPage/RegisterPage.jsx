import { useState } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import './RegisterPage.css';

function UserIcon() {
  return (
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
      <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2" />
      <circle cx="12" cy="7" r="4" />
    </svg>
  );
}

function LockIcon() {
  return (
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
      <rect x="3" y="11" width="18" height="11" rx="2" ry="2" />
      <path d="M7 11V7a5 5 0 0 1 10 0v4" />
    </svg>
  );
}

function RegisterPage() {
  const navigate = useNavigate();
  const [error, setError] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  
  const [form, setForm] = useState({
    firstName: '',
    lastName: '',
    email: '',
    username: '',
    password: '',
    day: '',
    month: '',
    year: '',
  });

  const handleChange = (field) => (e) => {
    setForm({ ...form, [field]: e.target.value });
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');

    if (!form.firstName || !form.email || !form.username || !form.password) {
      setError('Заполните все обязательные поля');
      return;
    }
    if (!form.year || !form.month || !form.day) {
      setError('Укажите дату рождения');
      return;
    }

    const birthDate = `${form.year}-${String(form.month).padStart(2, '0')}-${String(form.day).padStart(2, '0')}`;

    setIsLoading(true);

    try {
      const payload = {
        username: form.username,
        password: form.password,
        first_name: form.firstName,
        last_name: form.lastName || null,
        email: form.email,
        birth_date: birthDate,
      };

      const response = await fetch('http://localhost:8000/register', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(payload),
      });

      if (response.ok) {
        navigate('/login', { replace: true });
      } else {
        const errorData = await response.json();
        setError(errorData.detail || 'Ошибка при регистрации');
      }
    } catch (err) {
      setError('Ошибка сети. Проверьте, запущен ли сервер.');
      console.error('Register error:', err);
    } finally {
      setIsLoading(false);
    }
  };

  const days = Array.from({ length: 31 }, (_, i) => i + 1);
  const months = [
    'Январь', 'Февраль', 'Март', 'Апрель', 'Май', 'Июнь',
    'Июль', 'Август', 'Сентябрь', 'Октябрь', 'Ноябрь', 'Декабрь',
  ];
  const years = Array.from({ length: 127 }, (_, i) => new Date().getFullYear() - i);

  return (
    <div className="register-page">
      <div className="register-card">
        <h1 className="register-title">Регистрация</h1>

        <form className="register-form" onSubmit={handleSubmit}>
          {error && (
            <div style={{ color: '#e74c3c', marginBottom: '15px', textAlign: 'center', fontSize: '14px' }}>
              {error}
            </div>
          )}

          <div className="register-field">
            <input
              type="text"
              value={form.firstName}
              onChange={handleChange('firstName')}
              required
              disabled={isLoading}
            />
            {!form.firstName && (
              <span className="register-placeholder">
                Имя <span className="required">*</span>
              </span>
            )}
          </div>

          <div className="register-field">
            <input
              type="text"
              value={form.lastName}
              onChange={handleChange('lastName')}
              disabled={isLoading}
            />
            {!form.lastName && (
              <span className="register-placeholder">
                Фамилия
              </span>
            )}
          </div>

          <div className="register-field">
            <input
              type="email"
              value={form.email}
              onChange={handleChange('email')}
              required
              disabled={isLoading}
            />
            {!form.email && (
              <span className="register-placeholder">
                E-mail <span className="required">*</span>
              </span>
            )}
          </div>

          <div className="register-field-icon">
            <span className="register-field-icon__icon">
              <UserIcon />
            </span>
            <input
              type="text"
              value={form.username}
              onChange={handleChange('username')}
              required
              disabled={isLoading}
            />
            {!form.username && (
              <span className="register-placeholder register-placeholder--with-icon">
                Имя пользователя <span className="required">*</span>
              </span>
            )}
          </div>

          <div className="register-field-icon">
            <span className="register-field-icon__icon">
              <LockIcon />
            </span>
            <input
              type="password"
              value={form.password}
              onChange={handleChange('password')}
              required
              disabled={isLoading}
            />
            {!form.password && (
              <span className="register-placeholder register-placeholder--with-icon">
                Пароль <span className="required">*</span>
              </span>
            )}
          </div>

          <div className="register-birthdate">
            <span className="register-birthdate-label">Дата рождения</span>
            <div className="register-birthdate-selects">
              <select value={form.day} onChange={handleChange('day')} disabled={isLoading}>
                <option value="">День</option>
                {days.map(d => <option key={d} value={d}>{d}</option>)}
              </select>
              <select value={form.month} onChange={handleChange('month')} disabled={isLoading}>
                <option value="">Месяц</option>
                {months.map((m, i) => <option key={i} value={i + 1}>{m}</option>)}
              </select>
              <select value={form.year} onChange={handleChange('year')} disabled={isLoading}>
                <option value="">Год</option>
                {years.map(y => <option key={y} value={y}>{y}</option>)}
              </select>
            </div>
          </div>

          <button type="submit" className="register-button" disabled={isLoading}>
            {isLoading ? 'Регистрация...' : 'Зарегистрироваться'}
          </button>

          <div className="register-login-link">
            Уже есть аккаунт? <Link to="/login">Войти</Link>
          </div>
        </form>
      </div>
    </div>
  );
}

export default RegisterPage;