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
      {!grouped && <div className="message-avatar" />}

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
      </div>
    </div>
  );
}

export default Message;