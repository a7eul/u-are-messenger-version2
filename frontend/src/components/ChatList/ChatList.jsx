import './ChatList.css';

function ChatList({ chats, activeChatId, onSelectChat }) {
  return (
    <div className="chat-list">
      {chats.map(chat => (
        <div
          key={chat.id}
          className={`chat-item ${activeChatId === chat.id ? 'active' : ''}`}
          onClick={() => onSelectChat(chat.id, chat)}
        >
          <div className="chat-avatar" />
          <div className="chat-info">
            <div className="chat-name">{chat.name}</div>
            <div className="chat-message">{chat.message}</div>
          </div>
        </div>
      ))}
    </div>
  );
}

export default ChatList;