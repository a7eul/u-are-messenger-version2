import { useNavigate } from 'react-router-dom';
import LoginForm from '../../components/LoginForm/LoginForm';
import './LoginPage.css';

function LoginPage() {
  const navigate = useNavigate();

  const handleLogin = (data) => {
    navigate('/chat', { replace: true });
  };

  return (
    <div className="login-page">
      <LoginForm onLogin={handleLogin} />
    </div>
  );
}

export default LoginPage;