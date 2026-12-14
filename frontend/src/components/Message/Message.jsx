import './Message.css';

const formatDateTime = (isoString) => {
  if (!isoString) return '';
  const dateStr = isoString.endsWith('Z') ? isoString : `${isoString}Z`;
  const date = new Date(dateStr);
  const time = date.toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' });
  const dateFormatted = date.toLocaleDateString('ru-RU', { day: '2-digit', month: '2-digit', year: 'numeric' });
  return `${dateFormatted} ${time}`;
};

const isImage = (url) => /\.(jpg|jpeg|png|gif|webp)$/i.test(url || '');

function Message({
  message_id,
  sender,
  reply_to,
  content,
  file_url,
  file_name,
  created_at,
  is_deleted,
  grouped,
  onReply,
  onAvatarClick,
  isOwn,
  onDelete,
  onEdit,
}) {
  if (is_deleted) {
    return (
      <div className="message message-deleted">
        <div className="message-avatar" />
        <div className="message-body">
          <div className="message-header">
            <span className="message-sender">{sender?.username || 'Неизвестно'}</span>
          </div>
          <span className="message-text message-text-deleted">Сообщение удалено</span>
        </div>
      </div>
    );
  }

  const senderInitial = (sender?.username || '?')[0].toUpperCase();
  const replyInitial = reply_to?.sender?.username ? reply_to.sender.username[0].toUpperCase() : '?';

  return (
    <div className={`message ${grouped ? 'message-grouped' : ''}`}>
      {!grouped && (
        <div
          className="message-avatar message-avatar--clickable"
          onClick={() => onAvatarClick && onAvatarClick(sender?.user_id)}
          title="Открыть профиль"
        >
          {sender?.avatar ? (
            <img src={sender.avatar} alt="" className="message-avatar-img" />
          ) : (
            <span className="message-avatar-initial">{senderInitial}</span>
          )}
        </div>
      )}

      <div className="message-body">
        {reply_to && (
          <div className="message-reply">
            <div className="message-reply-bar" />
            <div className="message-reply-content">
              <div className="message-reply-avatar">
                {reply_to.sender?.avatar ? (
                  <img src={reply_to.sender.avatar} alt="" className="message-reply-avatar-img" />
                ) : (
                  <span className="message-reply-avatar-initial">{replyInitial}</span>
                )}
              </div>
              <div className="message-reply-text-wrap">
                <span className="message-reply-sender">{reply_to.sender?.username}</span>
                <span className="message-reply-text">{reply_to.content}</span>
              </div>
            </div>
          </div>
        )}

        {!grouped && (
          <div className="message-header">
            <span className="message-sender">{sender?.username}</span>
            <span className="message-date">{formatDateTime(created_at)}</span>
          </div>
        )}

        {grouped && <div className="message-time">{formatDateTime(created_at)}</div>}

        {content && <div className="message-text">{content}</div>}

        {file_url && (
          <div className="message-file">
            {isImage(file_url) ? (
              <a href={file_url} target="_blank" rel="noopener noreferrer" className="message-file-image-wrap">
                <img src={file_url} alt={file_name || ''} className="message-file-image" />
              </a>
            ) : (
              <a href={file_url} target="_blank" rel="noopener noreferrer" className="message-file-link">
                <div className="message-file-icon">
                  <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                    <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" />
                    <polyline points="14 2 14 8 20 8" />
                    <line x1="16" y1="13" x2="8" y2="13" />
                    <line x1="16" y1="17" x2="8" y2="17" />
                    <polyline points="10 9 9 9 8 9" />
                  </svg>
                </div>
                <div className="message-file-meta">
                  <span className="message-file-name">{file_name || 'Файл'}</span>
                  <span className="message-file-type">Нажмите, чтобы скачать</span>
                </div>
              </a>
            )}
          </div>
        )}

        {isOwn && (
          <div className="message-actions">
            <button
              type="button"
              className="message-action-btn"
              onClick={() => onEdit && onEdit({ message_id, content })}
              title="Редактировать"
            >
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7" />
                <path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z" />
              </svg>
            </button>
            <button
              type="button"
              className="message-action-btn message-action-btn--delete"
              onClick={() => onDelete && onDelete(message_id)}
              title="Удалить"
            >
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <polyline points="3 6 5 6 21 6" />
                <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2" />
              </svg>
            </button>
          </div>
        )}

        {onReply && (
          <button
            type="button"
            className="message-reply-btn"
            onClick={() => onReply({
              message_id,
              sender: { username: sender?.username, user_id: sender?.user_id, avatar: sender?.avatar },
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