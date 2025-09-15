package dto

type CreateSnippetRequest struct {
	Title       string   `json:"title" binding:"required,max=100"`
	Description string   `json:"description" binding:"max=500"`
	Code        string   `json:"code" binding:"required"`
	Language    string   `json:"language" binding:"required,max=50"`
	AccessLevel string   `json:"access_level" binding:"required,oneof=private public"`
	Tags        []string `json:"tags"`
}

type UpdateSnippetRequest = CreateSnippetRequest
