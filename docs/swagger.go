// Package classification CodeStash API.
//
// Documentation of CodeStash API.
//
//     Schemes: http, https
//     BasePath: /api/v1
//     Version: 1.0.0
//     Host: localhost:8080
//
//     Consumes:
//     - application/json
//
//     Produces:
//     - application/json
//
//     Security:
//     - bearer
//
//     SecurityDefinitions:
//     - bearer:
//          type: apiKey
//          name: Authorization
//          in: header
//
// swagger:meta
package docs

// NOTE: This file is not meant to be executed. It only contains documentation for swagger.

import (
	"codestash/internal/dto"
	"codestash/internal/models"
)

// HTTP status code 200 and user model in data
// swagger:response userResponse
type userResponseWrapper struct {
	// in:body
	Body struct {
		Data models.User `json:"data"`
	}
}

// HTTP status code 200 and list of users in data
// swagger:response usersResponse
type usersResponseWrapper struct {
	// in:body
	Body struct {
		Data []models.User `json:"data"`
	}
}

// HTTP status code 200 and snippet model in data
// swagger:response snippetResponse
type snippetResponseWrapper struct {
	// in:body
	Body struct {
		Data models.Snippet `json:"data"`
	}
}

// HTTP status code 200 and list of snippets in data
// swagger:response snippetsResponse
type snippetsResponseWrapper struct {
	// in:body
	Body struct {
		Data []models.Snippet `json:"data"`
	}
}

// HTTP status code 200 and paginated result in data
// swagger:response paginatedResponse
type paginatedResponseWrapper struct {
	// in:body
	Body models.PaginatedResult
}

// HTTP status code 200 and tag model in data
// swagger:response tagResponse
type tagResponseWrapper struct {
	// in:body
	Body struct {
		Data models.Tag `json:"data"`
	}
}

// HTTP status code 200 and list of tags in data
// swagger:response tagsResponse
type tagsResponseWrapper struct {
	// in:body
	Body struct {
		Data []models.Tag `json:"data"`
	}
}

// HTTP status code 200 and login response
// swagger:response loginResponse
type loginResponseWrapper struct {
	// in:body
	Body dto.LoginResponse
}

// HTTP status code 400 and error message
// swagger:response badRequest
type badRequestWrapper struct {
	// in:body
	Body struct {
		Error string `json:"error"`
	}
}

// HTTP status code 401 and error message
// swagger:response unauthorized
type unauthorizedWrapper struct {
	// in:body
	Body struct {
		Error string `json:"error"`
	}
}

// HTTP status code 404 and error message
// swagger:response notFound
type notFoundWrapper struct {
	// in:body
	Body struct {
		Error string `json:"error"`
	}
}

// HTTP status code 500 and error message
// swagger:response internalServerError
type internalServerErrorWrapper struct {
	// in:body
	Body struct {
		Error string `json:"error"`
	}
}

// Register request
// swagger:parameters register
type registerParamsWrapper struct {
	// in:body
	Body dto.RegisterRequest
}

// Login request
// swagger:parameters login
type loginParamsWrapper struct {
	// in:body
	Body dto.LoginRequest
}

// Update profile request
// swagger:parameters updateProfile
type updateProfileParamsWrapper struct {
	// in:body
	Body dto.UpdateProfileRequest
}

// Create snippet request
// swagger:parameters createSnippet
type createSnippetParamsWrapper struct {
	// in:body
	Body dto.CreateSnippetRequest
}

// Update snippet request
// swagger:parameters updateSnippet
type updateSnippetParamsWrapper struct {
	// in:body
	Body dto.UpdateSnippetRequest
}

// Create tag request
// swagger:parameters createTag
type createTagParamsWrapper struct {
	// in:body
	Body struct {
		Name string `json:"name" binding:"required"`
	}
}

// Update tag request
// swagger:parameters updateTag
type updateTagParamsWrapper struct {
	// in:body
	Body struct {
		Name string `json:"name" binding:"required"`
	}
}

// Pagination query parameters
// swagger:parameters getAllSnippets getUserSnippets searchSnippets
type paginationParamsWrapper struct {
	// Page number
	// in: query
	// minimum: 1
	// default: 1
	Page int `json:"page"`

	// Page size
	// in: query
	// minimum: 1
	// maximum: 100
	// default: 10
	PageSize int `json:"page_size"`
}