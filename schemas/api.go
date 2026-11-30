package schemas

import (
	"adeeb_huma/internal/errs"

	"github.com/danielgtaylor/huma/v2"
)

type BaseResponse struct {
	Body   BaseResponse_JSONBody
	Status int
}

type BaseResponse_JSONBody struct {
	Message string `json:"message"`
}

type GetAll_Req struct {
	Limit  int `query:"limit" default:"100" required:"true" maximum:"100" minimum:"0" doc:"limit the number of data items."`
	Offset int `query:"offset" default:"0" minimum:"0" required:"true"`
}

type GetAll_Res[T any] struct {
	Body   GetAll_Res_Body[T]
	Status int
}

type GetAll_Res_Body[T any] struct {
	Data       []T   `json:"data"`
	Limit      int   `json:"limit"`
	Offset     int   `json:"offset"`
	TotalCount int64 `json:"total_count"`
}

type CreateMany_Res_Body[T any] struct {
	CreatedItems []T                               `json:"created_items"`
	SuccessCount int                               `json:"success_count"`
	InvalidItems []CreateMany_Res_Body_InvalidItem `json:"invalid_items"`
}

type CreateMany_Res_Body_InvalidItem struct {
	ItemIndex int    `json:"item_index"`
	Message   string `json:"message"`
}

type Update_Res struct {
	Status int
}

type Delete_Res struct {
	Status int
}

type AuthHeader struct {
	Auth string `header:"Authorization" required:"true"`
}

var AuthHeader_ReqParam = huma.Param{
	Name:     "Authorization",
	In:       "header",
	Required: true,
	Schema: &huma.Schema{
		Type: "string",
	},
}

var AuthError_ResSchema = huma.Response{
	Content: map[string]*huma.MediaType{
		"application/json": {
			Schema: &huma.Schema{
				Type: huma.TypeObject,
				Properties: map[string]*huma.Schema{
					"title": {
						Type:    huma.TypeString,
						Default: "Unauthorized",
					},
					"detail": {
						Type: huma.TypeString,
						Enum: []any{
							errs.AuthError_ReasonEnum_Header,
							errs.AuthError_ReasonEnum_InvalidToken,
							errs.AuthError_ReasonEnum_InvalidClaims,
							errs.AuthError_ReasonEnum_EXPIRED,
							errs.AuthError_ReasonEnum_USED,
							errs.AuthError_ReasonEnum_BANNED,
							errs.AuthError_ReasonEnum_IMMATURE,
							errs.AuthError_ReasonEnum_UNKNOWN,
							errs.AuthError_ReasonEnum_PERM,
							errs.AuthError_ReasonEnum_InvalidPass,
						},
					},
					"status": {
						Type:    huma.TypeNumber,
						Default: 401,
					},
				},
			},
		},
	},
}
