CREATE DATABASE auth_db;
CREATE DATABASE user_db;
CREATE DATABASE chat_db;
CREATE DATABASE message_db;
CREATE DATABASE file_db;
CREATE DATABASE email_db;
\c auth_db
CREATE TABLE users (
   user_id SERIAL PRIMARY KEY,
   username VARCHAR(50) UNIQUE NOT NULL,
   password_hash VARCHAR(255) NOT NULL,
   email VARCHAR(150) UNIQUE NOT NULL,
   is_email_verified BOOLEAN DEFAULT FALSE,
   created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE sessions (
   session_id SERIAL PRIMARY KEY,
   user_id INTEGER NOT NULL,
   device_info VARCHAR(255),
   ip_address VARCHAR(45),
   last_active TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
   is_active BOOLEAN DEFAULT TRUE
);
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_is_active ON sessions(is_active);
\c user_db
CREATE TABLE profiles (
   user_id INTEGER PRIMARY KEY,
   username VARCHAR(50), 
   first_name VARCHAR(100),
   last_name VARCHAR(100),
   birth_date DATE,
   avatar_url TEXT,
   about TEXT,
   last_seen TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
\c chat_db
CREATE TABLE chats (
   chat_id SERIAL PRIMARY KEY,
   title VARCHAR(200),
   type VARCHAR(20) NOT NULL CHECK (type IN ('private', 'group')),
   description TEXT,
   avatar_url TEXT,
   created_by INTEGER NOT NULL,
   created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE chat_members (
   member_id SERIAL PRIMARY KEY,
   chat_id INTEGER NOT NULL,
   user_id INTEGER NOT NULL,
   joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
   UNIQUE(chat_id, user_id)
);
CREATE INDEX idx_chat_members_chat_id ON chat_members(chat_id);
CREATE INDEX idx_chat_members_user_id ON chat_members(user_id);
\c message_db
CREATE TABLE messages (
   message_id SERIAL PRIMARY KEY,
   chat_id INTEGER NOT NULL,
   sender_id INTEGER NOT NULL,
   reply_to_id INTEGER,
   content TEXT NOT NULL,
   created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
   is_deleted BOOLEAN DEFAULT FALSE
);
CREATE INDEX idx_messages_chat_id_created ON messages(chat_id, created_at);
CREATE INDEX idx_messages_sender_id ON messages(sender_id);
CREATE TABLE read_receipts (
   id SERIAL PRIMARY KEY,
   message_id INTEGER NOT NULL,
   user_id INTEGER NOT NULL,
   read_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
   UNIQUE(message_id, user_id)
);
CREATE INDEX idx_read_receipts_message_id ON read_receipts(message_id);
CREATE INDEX idx_read_receipts_user_id ON read_receipts(user_id);
\c file_db
CREATE TABLE attachments (
   attachment_id SERIAL PRIMARY KEY,
   message_id INTEGER NOT NULL,
   file_url TEXT NOT NULL,
   file_name VARCHAR(255),
   file_size INTEGER
);
CREATE INDEX idx_attachments_message_id ON attachments(message_id);
\c email_db
CREATE TABLE email_verifications (
   verification_id SERIAL PRIMARY KEY,
   user_id INTEGER NOT NULL,
   email VARCHAR(150) NOT NULL,
   verification_token VARCHAR(255) UNIQUE NOT NULL,
   expires_at TIMESTAMP NOT NULL,
   is_verified BOOLEAN DEFAULT FALSE,
   created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
   verified_at TIMESTAMP
);
CREATE INDEX idx_email_verifications_token ON email_verifications(verification_token);
CREATE INDEX idx_email_verifications_user_id ON email_verifications(user_id);
CREATE INDEX idx_email_verifications_expires ON email_verifications(expires_at);


ALTER TABLE attachments ADD COLUMN IF NOT EXISTS mime_type VARCHAR(100);
ALTER TABLE attachments ADD COLUMN IF NOT EXISTS created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP;