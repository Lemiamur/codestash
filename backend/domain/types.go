package domain

type RegisterPayload struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginPayload struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
	Role  string `json:"role"`
}

type UserProfile struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

type UpdateUserPayload struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

type UpdateUserAdminPayload struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

type SnippetPayload struct {
	Title       string   `json:"title" binding:"required"`
	Description string   `json:"description"`
	Code        string   `json:"code" binding:"required"`
	Language    string   `json:"language" binding:"required"`
	IsPublic    bool     `json:"isPublic"`
	Tags        []string `json:"tags"`
}

type PopularTag struct {
	TagName string `json:"tagName"`
	Count   int    `json:"count"`
}

type ActiveUser struct {
	Username     string `json:"username"`
	SnippetCount int    `json:"snippetCount"`
}

type OwnerAnalytics struct {
	TotalUsers      int64        `json:"totalUsers"`
	TotalSnippets   int64        `json:"totalSnippets"`
	PopularTags     []PopularTag `json:"popularTags"`
	MostActiveUsers []ActiveUser `json:"mostActiveUsers"`
}
