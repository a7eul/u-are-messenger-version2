import './Message.css';

const formatDateTime = (isoString) => {
  if (!isoString) return '';
  const dateStr = isoString.endsWith('Z') ? isoString : `${isoString}Z`;
  const date = new Date(dateStr);
  
  const time = date.toLocaleTimeString('ru-RU', { 
    hour: '2-digit', 
    minute: '2-digit' 
  });
  
  const dateFormatted = date.toLocaleDateString('ru-RU', { 
    day: '2-digit', 
    month: '2-digit', 
    year: 'numeric' 
  });
  
  return `${dateFormatted} ${time}`;
};

function Message({
  message_id,
  sender,
  reply_to,
  content,
  created_at,
  is_deleted,
  grouped,
  onReply,
  onAvatarClick,
}) {
  if (is_deleted) {
    return (
      <div className="message message-deleted">
        <div className="message-avatar" />
        <div className="message-body">
          <div className="message-header">
            <span className="message-sender">{sender?.username || 'Неизвестно'}</span>
          </div>
          <span className="message-text message-text-deleted">
            Сообщение удалено
          </span>
        </div>
      </div>
    );
  }

  return (
    <div className={`message ${grouped ? 'message-grouped' : ''}`}>
      {!grouped && (
        <div 
          className="message-avatar message-avatar--clickable"
          onClick={() => onAvatarClick && onAvatarClick(sender?.user_id)}
          title="Открыть профиль"
        />
      )}

      <div className="message-body">
        {reply_to && (
          <div className="message-reply">
            <div className="message-reply-bar" />
            <div className="message-reply-content">
              <span className="message-reply-sender">
                {reply_to.sender?.username}
              </span>
              <span className="message-reply-text">
                {reply_to.content}
              </span>
            </div>
          </div>
        )}

        {!grouped && (
          <div className="message-header">
            <span className="message-sender">{sender?.username}</span>
            <span className="message-date">{formatDateTime(created_at)}</span>
          </div>
        )}

        {grouped && (
          <div className="message-time">
            {formatDateTime(created_at)}
          </div>
        )}

        {content && <div className="message-text">{content}</div>}

        {onReply && (
          <button 
            type="button" 
            className="message-reply-btn" 
            onClick={() => onReply({
              message_id,
              sender: { username: sender?.username },
              content,
            })}
            title="Ответить"
          >
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <polyline points="9 17 4 12 9 7" />
              <path d="M20 18v-2a4 4 0 0 0-4-4H4" />
            </svg>
          </button>
        )}
      </div>
    </div>
  );
}

export default Message;