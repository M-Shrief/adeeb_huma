package prose_qoutes

import (
	"adeeb_huma/internal/auth"
	"adeeb_huma/schemas"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func RegisterAPI(api huma.API) {

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodGet,
			Path:          "/api/v1/prose_qoutes",
			Summary:       "Get All",
			Description:   "Get All ProseQoutess",
			Tags:          []string{"ProseQoutes"},
			DefaultStatus: http.StatusOK,
		},
		GetAllProseQoutes_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodGet,
			Path:          "/api/v1/prose_qoutes/{id}",
			Summary:       "Get One",
			Description:   "Get One ProseQoutess",
			Tags:          []string{"ProseQoutes"},
			DefaultStatus: http.StatusOK,
		},
		GetOneProseQoute_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodPost,
			Path:          "/api/v1/prose_qoutes",
			Summary:       "Create One",
			Description:   "Create One ProseQoute",
			Tags:          []string{"ProseQoutes"},
			DefaultStatus: http.StatusCreated,
			Middlewares:   huma.Middlewares{auth.VerifyAdminstratorMiddleware(api)},
			Parameters: []*huma.Param{
				&schemas.AuthHeader_ReqParam,
			},
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		CreateOneProseQoute_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodPost,
			Path:          "/api/v1/prose_qoutes/many",
			Summary:       "Create Many",
			Description:   "Create Many ProseQoutes",
			Tags:          []string{"ProseQoutes"},
			DefaultStatus: http.StatusCreated,
			Middlewares:   huma.Middlewares{auth.VerifyAdminstratorMiddleware(api)},
			Parameters: []*huma.Param{
				&schemas.AuthHeader_ReqParam,
			},
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		CreateManyProseQoutes_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodPut,
			Path:          "/api/v1/prose_qoutes/{id}",
			Summary:       "Update One",
			Description:   "Update One ProseQoute",
			Tags:          []string{"ProseQoutes"},
			DefaultStatus: http.StatusNoContent,
			Middlewares:   huma.Middlewares{auth.VerifyAdminstratorMiddleware(api)},
			Parameters: []*huma.Param{
				&schemas.AuthHeader_ReqParam,
			},
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		UpdateProseQoute_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodDelete,
			Path:          "/api/v1/prose_qoutes/{id}",
			Summary:       "Delete One",
			Description:   "Delete One ProseQoute",
			Tags:          []string{"ProseQoutes"},
			DefaultStatus: http.StatusNoContent,
			Middlewares:   huma.Middlewares{auth.VerifyAdminstratorMiddleware(api)},
			Parameters: []*huma.Param{
				&schemas.AuthHeader_ReqParam,
			},
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		DeleteProseQouteHandler,
	)

}
