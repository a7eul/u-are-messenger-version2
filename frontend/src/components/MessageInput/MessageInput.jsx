import { useState, useRef } from 'react';
import './MessageInput.css';

function MessageInput({ onSend, replyTo, onCancelReply }) {
  const [message, setMessage] = useState('');
  const [sending, setSending] = useState(false);
  const [file, setFile] = useState(null);
  const [filePreview, setFilePreview] = useState(null);
  const fileInputRef = useRef(null);

  const handleAttachClick = () => {
    fileInputRef.current?.click();
  };

  const handleFileChange = (e) => {
    const f = e.target.files?.[0];
    if (!f) return;
    setFile(f);
    if (f.type.startsWith('image/')) {
      const url = URL.createObjectURL(f);
      setFilePreview(url);
    } else {
      setFilePreview(null);
    }
    e.target.value = '';
  };

  const handleRemoveFile = () => {
    if (filePreview) URL.revokeObjectURL(filePreview);
    setFile(null);
    setFilePreview(null);
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    const trimmed = message.trim();
    if ((!trimmed && !file) || sending || !onSend) return;

    setSending(true);
    try {
      await onSend(trimmed, file);
      setMessage('');
      handleRemoveFile();
    } catch (err) {
      console.error('Send failed:', err);
    } finally {
      setSending(false);
    }
  };

  return (
    <form className="message-input" onSubmit={handleSubmit}>
      {replyTo && (
        <div className="message-input-reply">
          <div className="message-input-reply-content">
            <span className="message-input-reply-author">
              {replyTo.sender?.username}
            </span>
            <span className="message-input-reply-text">
              {replyTo.content}
            </span>
          </div>
          <button 
            type="button" 
            className="message-input-reply-cancel" 
            onClick={onCancelReply}
            title="Отменить ответ"
          >
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round">
              <line x1="18" y1="6" x2="6" y2="18" />
              <line x1="6" y1="6" x2="18" y2="18" />
            </svg>
          </button>
        </div>
      )}

      {filePreview && (
        <div className="message-input-file-preview">
          <img src={filePreview} alt="" className="message-input-file-preview-img" />
          <button type="button" className="message-input-file-remove" onClick={handleRemoveFile}>
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round">
              <line x1="18" y1="6" x2="6" y2="18" />
              <line x1="6" y1="6" x2="18" y2="18" />
            </svg>
          </button>
        </div>
      )}

      {file && !filePreview && (
        <div className="message-input-file-name">
          <span>{file.name}</span>
          <button type="button" className="message-input-file-remove" onClick={handleRemoveFile}>
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round">
              <line x1="18" y1="6" x2="6" y2="18" />
              <line x1="6" y1="6" x2="18" y2="18" />
            </svg>
          </button>
        </div>
      )}

      <button type="button" className="attach-button" onClick={handleAttachClick}>
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
          <path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48" />
        </svg>
      </button>

      <input
        ref={fileInputRef}
        type="file"
        className="attach-input"
        onChange={handleFileChange}
        accept="image/*,application/pdf,.doc,.docx,.txt"
      />

      <input
        type="text"
        placeholder="Сообщение"
        value={message}
        onChange={(e) => setMessage(e.target.value)}
        className="input-field"
        disabled={sending}
      />
    </form>
  );
}

export default MessageInput;