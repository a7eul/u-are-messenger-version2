import { useState } from 'react';
import { Link } from 'react-router-dom';
import { useAuth } from '../../context/AuthContext';   // ← ЭТОТ ИМПОРТ БЫЛ ПРОПУЩЕН
import './LoginForm.css';

function UserIcon() {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
      <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2" />
      <circle cx="12" cy="7" r="4" />
    </svg>
  );
}

function LockIcon() {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
      <rect x="3" y="11" width="18" height="11" rx="2" ry="2" />
      <path d="M7 11V7a5 5 0 0 1 10 0v4" />
    </svg>
  );
}

function LoginForm({ onLogin }) {
  const { login } = useAuth();
  const [loginValue, setLoginValue] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [isLoading, setIsLoading] = useState(false);

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');

    if (!loginValue || !password) {
      setError('Заполните все поля');
      return;
    }

    setIsLoading(true);

    try {
      const response = await fetch('http://localhost:8000/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username: loginValue, password }),
      });

      if (response.ok) {
        const data = await response.json();
        login(data.access_token);   // обновляет токен в контексте → /me перезагрузится
        onLogin(data);
      } else {
        const errorData = await response.json().catch(() => ({}));
        setError(errorData.detail || 'Неверный логин или пароль');
      }
    } catch (err) {
      setError('Ошибка сети. Проверьте, запущен ли сервер.');
      console.error('Login error:', err);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <form className="login-form" onSubmit={handleSubmit}>
      <h2 className="login-title">Вход</h2>

      {error && (
        <div style={{ color: 'red', marginBottom: '10px', textAlign: 'center' }}>
          {error}
        </div>
      )}

      <label className="login-field login-field--login">
        <span className="login-icon"><UserIcon /></span>
        <input
          type="text"
          placeholder="Логин"
          value={loginValue}
          onChange={(e) => setLoginValue(e.target.value)}
          autoComplete="username"
          disabled={isLoading}
        />
      </label>

      <label className="login-field login-field--password">
        <span className="login-icon"><LockIcon /></span>
        <input
          type="password"
          placeholder="Пароль"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          autoComplete="current-password"
          disabled={isLoading}
        />
      </label>

      <button type="submit" className="login-button" disabled={isLoading}>
        {isLoading ? 'Вход...' : 'Войти'}
      </button>

      <div className="login-register-link">
        Нет аккаунта? <Link to="/register">Зарегистрироваться</Link>
      </div>
    </form>
  );
}

export default LoginForm;