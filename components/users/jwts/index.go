package jwts

import (
	"adeeb_huma/schemas"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

var RefreshRoutePath = "/api/v1/jwts/refresh"

func RegisterAPI(api huma.API) {
	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodPost,
			Path:          RefreshRoutePath,
			Summary:       "Refresh JWT",
			Description:   "Rotate JWT pairs",
			Tags:          []string{"JWTs"},
			DefaultStatus: http.StatusCreated,
		},
		Refresh_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodGet,
			Path:          "/api/v1/jwts",
			Summary:       "Get All",
			Description:   "Get All JWTs",
			Tags:          []string{"JWTs"},
			DefaultStatus: http.StatusOK,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		GetAll_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodGet,
			Path:          "/api/v1/jwts/family/{id}",
			Summary:       "Get All with family_id",
			Description:   "Get All filtered with family_id",
			Tags:          []string{"JWTs"},
			DefaultStatus: http.StatusOK,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		GetAllWithFamilyID_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodGet,
			Path:          "/api/v1/jwts/user/{id}",
			Summary:       "Get All with user_id",
			Description:   "Get All filtered with user_id",
			Tags:          []string{"JWTs"},
			DefaultStatus: http.StatusOK,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		GetAllWithUserID_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodGet,
			Path:          "/api/v1/jwts/{id}",
			Summary:       "Get One",
			Description:   "Get One JWT",
			Tags:          []string{"JWTs"},
			DefaultStatus: http.StatusOK,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		GetOneByID_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodPut,
			Path:          "/api/v1/jwts/family/{id}/ban",
			Summary:       "Ban By Family",
			Description:   "Ban JWTs by FamilyID",
			Tags:          []string{"JWTs"},
			DefaultStatus: http.StatusNoContent,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		BanJWTsByFamily_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodPut,
			Path:          "/api/v1/jwts/user/{id}/ban",
			Summary:       "Ban By User",
			Description:   "Ban JWTs by UserID",
			Tags:          []string{"JWTs"},
			DefaultStatus: http.StatusNoContent,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		BanJWTsByUser_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodPut,
			Path:          "/api/v1/jwts/{id}/ban",
			Summary:       "Ban One",
			Description:   "Ban One JWT",
			Tags:          []string{"JWTs"},
			DefaultStatus: http.StatusNoContent,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		BanOneByID_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodPut,
			Path:          "/api/v1/jwts/{id}",
			Summary:       "Update One",
			Description:   "Update One JWT",
			Tags:          []string{"JWTs"},
			DefaultStatus: http.StatusNoContent,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		UpdateOneByID_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodDelete,
			Path:          "/api/v1/jwts/cleanup",
			Summary:       "Cleanup",
			Description:   "Cleanup JWTs",
			Tags:          []string{"JWTs"},
			DefaultStatus: http.StatusNoContent,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		Cleanup_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodDelete,
			Path:          "/api/v1/jwts/{id}",
			Summary:       "Delete One",
			Description:   "Delete One JWT",
			Tags:          []string{"JWTs"},
			DefaultStatus: http.StatusNoContent,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		DeleteOneByID_Handler,
	)

}
