package domain


// Task status & priority (SRS 7.14)
const (
	TaskStatusTodo       = "todo"
	TaskStatusInProgress = "inProgress"
	TaskStatusCompleted  = "completed"
	TaskStatusCancelled  = "cancelled"

	TaskPriorityLow    = "low"
	TaskPriorityMedium = "medium"
	TaskPriorityHigh   = "high"
	TaskPriorityUrgent = "urgent"
)

// User (SRS 15)
type User struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

// Task (SRS 16)
type Task struct {
	ID          string  `json:"id"`
	UserID      string  `json:"userId"`
	Title       string  `json:"title"`
	Description string  `json:"description,omitempty"`
	Status      string  `json:"status"`
	Priority    string  `json:"priority"`
	DueDate     *string `json:"dueDate,omitempty"`
	DueTime     *string `json:"dueTime,omitempty"`
	ProjectID   *string `json:"projectId,omitempty"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
	CompletedAt *string `json:"completedAt,omitempty"`
}

// Note (SRS 15)
type Note struct {
	ID        string `json:"id"`
	UserID    string `json:"userId"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// InboxItem (SRS 17)
type InboxItem struct {
	ID               string  `json:"id"`
	UserID           string  `json:"userId"`
	Source           string  `json:"source"`
	Content          string  `json:"content"`
	ContentType      string  `json:"contentType"`
	ProcessingStatus string  `json:"processingStatus"`
	AIResult         any     `json:"aiResult,omitempty"`
	CreatedAt        string  `json:"createdAt"`
	ProcessedAt      *string `json:"processedAt,omitempty"`
}

// Inbox processing status (SRS 17)
const (
	InboxUnprocessed = "unprocessed"
	InboxProcessed   = "processed"
)

// Reminder (SRS 7.7)
type Reminder struct {
	ID        string  `json:"id"`
	UserID    string  `json:"userId"`
	Title     string  `json:"title"`
	RemindAt  string  `json:"remindAt"`
	TaskID    *string `json:"taskId,omitempty"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
}

// Conversation (SRS 15)
type Conversation struct {
	ID        string `json:"id"`
	UserID    string `json:"userId"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// Message roles
const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
)

// Message (SRS 15)
type Message struct {
	ID             string `json:"id"`
	ConversationID string `json:"conversationId"`
	Role           string `json:"role"`
	Text           string `json:"text"`
	CreatedAt      string `json:"createdAt"`
}

// Integration status (SRS 18)
const (
	IntegrationConnected    = "connected"
	IntegrationDisconnected = "disconnected"
)

// Integration (SRS 18)
type Integration struct {
	ID                 string  `json:"id"`
	UserID             string  `json:"userId"`
	Provider           string  `json:"provider"`
	ExternalAccountID  string  `json:"externalAccountId,omitempty"`
	Status             string  `json:"status"`
	AccessTokenRef     string  `json:"-"`
	CreatedAt          string  `json:"createdAt"`
	UpdatedAt          string  `json:"updatedAt"`
}
