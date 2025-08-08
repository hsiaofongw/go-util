package comment

type Comment struct {
	ID        string `json:"id"`
	TopicID   string `json:"topic_id"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
