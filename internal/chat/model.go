package chat

type Chat struct {
	ChatID    int    `json:"chat_id"`
	Type      string `json:"type"`
	Title     string `json:"title"`
	AvatarURL string `json:"avatar_url"`
}

type ChatItem struct {
	ChatID            int    `json:"chat_id"`
	Title             string `json:"title"`
	Type              string `json:"type"`
	ParticipantsCount int    `json:"participants_count"`
	AvatarURL         string `json:"avatar_url"`
	OtherUserID       int    `json:"other_user_id,omitempty"`
	OtherFirstName    string `json:"other_first_name,omitempty"`
	OtherLastName     string `json:"other_last_name,omitempty"`
	OtherUsername     string `json:"other_username,omitempty"`
	OtherAvatarURL    string `json:"other_avatar_url"`
}