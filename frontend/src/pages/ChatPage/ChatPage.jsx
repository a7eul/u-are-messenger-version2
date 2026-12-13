import { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import Sidebar from '../../components/Sidebar/Sidebar';
import ChatArea from '../../components/ChatArea/ChatArea';
import NarrowPanel from '../../components/NarrowPanel/NarrowPanel';
import { useAuth } from '../../context/AuthContext';
import './ChatPage.css';

function ChatPage() {
  const [activeChatId, setActiveChatId] = useState(null);
  const [activeChat, setActiveChat] = useState(null);
  const { currentUser, chats, setChats, loading } = useAuth();
  const navigate = useNavigate();

  useEffect(() => {
    if (!loading && !currentUser) {
      navigate('/login', { replace: true });
    }
  }, [loading, currentUser, navigate]);

  if (loading) {
    return <div className="loading">Загрузка...</div>;
  }

  if (!currentUser) {
    return null;
  }

  const handleSelectChat = (chatId, chatObj) => {
    setActiveChatId(chatId);
    if (chatObj) {
      setActiveChat(chatObj);
    } else {
      const chat = chats.find(c => c.id === chatId);
      setActiveChat(chat);
    }
  };

  return (
    <div className="chat-page">
      <header className="chat-header" />
      <NarrowPanel />
      <Sidebar 
        activeChatId={activeChatId}
        onSelectChat={handleSelectChat}
        chats={chats}
        setChats={setChats}
      />
      <ChatArea 
        chat={activeChat}
        chatId={activeChatId}
        currentUser={currentUser}
      />
    </div>
  );
}

export default ChatPage;