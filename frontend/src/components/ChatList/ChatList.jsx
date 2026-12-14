import './ChatList.css';

function ChatList({ chats, activeChatId, onSelectChat, onDeleteChat }) {
  return (
    <div className="chat-list">
      {chats.map(chat => {
        const initial = (chat.name || '?')[0].toUpperCase();
        return (
          <div
            key={chat.id}
            className={`chat-item ${activeChatId === chat.id ? 'active' : ''}`}
            onClick={() => onSelectChat(chat.id, chat)}
          >
            <div className="chat-avatar">
              {chat.avatar ? (
                <img src={chat.avatar} alt="" className="chat-avatar-img" />
              ) : (
                <span className="chat-avatar-initial">{initial}</span>
              )}
            </div>
            <div className="chat-info">
              <div className="chat-name">{chat.name}</div>
              <div className="chat-message">{chat.message}</div>
            </div>
            {onDeleteChat && (
              <button
                type="button"
                className="chat-delete-btn"
                onClick={(e) => {
                  e.stopPropagation();
                  onDeleteChat(chat);
                }}
                title="Удалить чат"
              >
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <polyline points="3 6 5 6 21 6" />
                  <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2" />
                </svg>
              </button>
            )}
          </div>
        );
      })}
    </div>
  );
}

export default ChatList;