package orders

import (
	"adeeb_huma/schemas"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func RegisterAPI(api huma.API) {

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodGet,
			Path:          "/api/v1/orders",
			Summary:       "Get All",
			Description:   "Get All Order",
			Tags:          []string{"Orders"},
			DefaultStatus: http.StatusOK,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		GetAllOrders_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodGet,
			Path:          "/api/v1/orders/me",
			Summary:       "Get User orders",
			Description:   "Get User Order",
			Tags:          []string{"Orders"},
			DefaultStatus: http.StatusOK,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		GetUserOrders_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodGet,
			Path:          "/api/v1/orders/{id}",
			Summary:       "Get One",
			Description:   "Get One Order",
			Tags:          []string{"Orders"},
			DefaultStatus: http.StatusOK,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		GetOrderByID_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodPost,
			Path:          "/api/v1/orders",
			Summary:       "Create One",
			Description:   "Create One Order",
			Tags:          []string{"Orders"},
			DefaultStatus: http.StatusCreated,
		},
		CreateOneOrder_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodPost,
			Path:          "/api/v1/orders/many",
			Summary:       "Create Many",
			Description:   "Create Many Order",
			Tags:          []string{"Orders"},
			DefaultStatus: http.StatusCreated,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		CreateManyOrder_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodPost,
			Path:          "/api/v1/orders/{id}/prints",
			Summary:       "Add Print",
			Description:   "Add One Print",
			Tags:          []string{"Orders"},
			DefaultStatus: http.StatusCreated,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		AddOnePrint_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodPost,
			Path:          "/api/v1/orders/{id}/prints/many",
			Summary:       "Add Prints",
			Description:   "Add One Print",
			Tags:          []string{"Orders"},
			DefaultStatus: http.StatusCreated,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		AddManyPrints_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodPut,
			Path:          "/api/v1/orders/{id}",
			Summary:       "Update Order",
			Description:   "Update One Order",
			Tags:          []string{"Orders"},
			DefaultStatus: http.StatusNoContent,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		UpdateOrder_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodPut,
			Path:          "/api/v1/orders/{order_id}/prints/{print_id}",
			Summary:       "Update Print",
			Description:   "Update One Order",
			Tags:          []string{"Orders"},
			DefaultStatus: http.StatusNoContent,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		UpdatePrint_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodDelete,
			Path:          "/api/v1/orders/{id}",
			Summary:       "Delete Order",
			Description:   "Delete One Order",
			Tags:          []string{"Orders"},
			DefaultStatus: http.StatusNoContent,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		DeleteOrder_Handler,
	)

	huma.Register(
		api,
		huma.Operation{
			Method:        http.MethodDelete,
			Path:          "/api/v1/orders/{order_id}/prints/{print_id}",
			Summary:       "Delete Print",
			Description:   "Delete One Print",
			Tags:          []string{"Orders"},
			DefaultStatus: http.StatusNoContent,
			Responses: map[string]*huma.Response{
				"Unauthorized": &schemas.AuthError_ResSchema,
			},
		},
		DeletePrint_Handler,
	)

}
