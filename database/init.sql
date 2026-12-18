CREATE TABLE IF NOT EXISTS users (
   user_id       SERIAL PRIMARY KEY,
   username      VARCHAR(50)  UNIQUE NOT NULL,
   password_hash VARCHAR(255) NOT NULL,
   email         VARCHAR(150) UNIQUE NOT NULL,
   is_email_verified BOOLEAN DEFAULT FALSE,
   created_at    TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS sessions (
   session_id  SERIAL PRIMARY KEY,
   user_id     INTEGER      NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
   device_info VARCHAR(255),
   ip_address  VARCHAR(45),
   last_active TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
   is_active   BOOLEAN      DEFAULT TRUE
);
CREATE INDEX IF NOT EXISTS idx_sessions_user_id   ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_is_active ON sessions(is_active);

CREATE TABLE IF NOT EXISTS profiles (
   user_id    INTEGER PRIMARY KEY REFERENCES users(user_id) ON DELETE CASCADE,
   username   VARCHAR(50),
   first_name VARCHAR(100),
   last_name  VARCHAR(100),
   birth_date DATE,
   avatar_url TEXT,
   about      TEXT,
   theme      VARCHAR(20) DEFAULT 'purple',
   last_seen  TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS chats (
   chat_id     SERIAL PRIMARY KEY,
   title       VARCHAR(200),
   type        VARCHAR(20) NOT NULL CHECK (type IN ('private', 'group')),
   description TEXT,
   avatar_url  TEXT,
   created_by  INTEGER NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
   created_at  TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS chat_members (
   member_id SERIAL PRIMARY KEY,
   chat_id   INTEGER NOT NULL REFERENCES chats(chat_id) ON DELETE CASCADE,
   user_id   INTEGER NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
   joined_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
   UNIQUE(chat_id, user_id)
);
CREATE INDEX IF NOT EXISTS idx_chat_members_chat_id ON chat_members(chat_id);
CREATE INDEX IF NOT EXISTS idx_chat_members_user_id ON chat_members(user_id);

CREATE TABLE IF NOT EXISTS messages (
   message_id  SERIAL PRIMARY KEY,
   chat_id     INTEGER NOT NULL REFERENCES chats(chat_id) ON DELETE CASCADE,
   sender_id   INTEGER NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
   reply_to_id INTEGER REFERENCES messages(message_id) ON DELETE SET NULL,
   content     TEXT    NOT NULL,
   created_at  TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
   is_deleted  BOOLEAN DEFAULT FALSE
);
CREATE INDEX IF NOT EXISTS idx_messages_chat_id_created ON messages(chat_id, created_at);
CREATE INDEX IF NOT EXISTS idx_messages_sender_id       ON messages(sender_id);

CREATE TABLE IF NOT EXISTS read_receipts (
   id         SERIAL PRIMARY KEY,
   message_id INTEGER NOT NULL REFERENCES messages(message_id) ON DELETE CASCADE,
   user_id    INTEGER NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
   read_at    TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
   UNIQUE(message_id, user_id)
);
CREATE INDEX IF NOT EXISTS idx_read_receipts_message_id ON read_receipts(message_id);
CREATE INDEX IF NOT EXISTS idx_read_receipts_user_id    ON read_receipts(user_id);

CREATE TABLE IF NOT EXISTS attachments (
   attachment_id SERIAL PRIMARY KEY,
   message_id    INTEGER NOT NULL REFERENCES messages(message_id) ON DELETE CASCADE,
   file_url      TEXT    NOT NULL,
   file_name     VARCHAR(255),
   file_size     INTEGER,
   mime_type     VARCHAR(100),
   created_at    TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_attachments_message_id ON attachments(message_id);

CREATE TABLE IF NOT EXISTS email_verifications (
   verification_id    SERIAL PRIMARY KEY,
   user_id            INTEGER      NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
   email              VARCHAR(150) NOT NULL,
   verification_token VARCHAR(255) UNIQUE NOT NULL,
   expires_at         TIMESTAMP WITH TIME ZONE NOT NULL,
   is_verified        BOOLEAN      DEFAULT FALSE,
   created_at         TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
   verified_at        TIMESTAMP WITH TIME ZONE
);
CREATE INDEX IF NOT EXISTS idx_email_verifications_token   ON email_verifications(verification_token);
CREATE INDEX IF NOT EXISTS idx_email_verifications_user_id ON email_verifications(user_id);
CREATE INDEX IF NOT EXISTS idx_email_verifications_expires ON email_verifications(expires_at);