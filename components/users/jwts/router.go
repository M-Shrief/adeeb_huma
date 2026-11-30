package jwts

import (
	"adeeb_huma/internal/auth"
	"adeeb_huma/internal/errs"
	"adeeb_huma/internal/logger"
	"adeeb_huma/schemas"
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

func Refresh_Handler(ctx context.Context, input *Refresh_Req) (*Refresh_Res, error) {
	access_token, refresh_token, err := Refresh_Service(ctx, input.RefreshToken.Value)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, huma.Error401Unauthorized(string(auth_error.Reason))
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusNotFound:
				return nil, huma.Error404NotFound("JWT's not found")
			case http.StatusBadRequest:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			default:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /jwts/{id}")
			return nil, huma.Error400BadRequest("Bad request, try again later")
		}
	}
	res := &Refresh_Res{
		SetCookie: auth.NewRefreshCookie(*refresh_token, RefreshRoutePath),
		Body:      Refresh_Res_Body{AccessToken: *access_token},
		Status:    http.StatusOK,
	}

	return res, nil

}

func GetAll_Handler(ctx context.Context, input *GetAllJWTs_Req) (*schemas.GetAll_Res[schemas.JWT_Descriptive], error) {
	result, err := GetAll_Service(input.Auth, input.Limit, input.Offset, nil, nil)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, huma.Error401Unauthorized(string(auth_error.Reason))
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusBadRequest:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			default:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /jwts")
			return nil, huma.Error400BadRequest("Bad request, try again later")
		}
	}

	res := &schemas.GetAll_Res[schemas.JWT_Descriptive]{
		Body:   *result,
		Status: http.StatusOK,
	}

	return res, nil
}

func GetAllWithFamilyID_Handler(ctx context.Context, input *GetAllJWTsWithFilters_Req) (*schemas.GetAll_Res[schemas.JWT_Descriptive], error) {
	result, err := GetAll_Service(input.Auth, input.Limit, input.Offset, &input.ID, nil)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, huma.Error401Unauthorized(string(auth_error.Reason))
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusBadRequest:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			default:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /jwts/family/{id}")
			return nil, huma.Error400BadRequest("Bad request, try again later")
		}
	}

	res := &schemas.GetAll_Res[schemas.JWT_Descriptive]{
		Body:   *result,
		Status: http.StatusOK,
	}

	return res, nil
}

func GetAllWithUserID_Handler(ctx context.Context, input *GetAllJWTsWithFilters_Req) (*schemas.GetAll_Res[schemas.JWT_Descriptive], error) {
	result, err := GetAll_Service(input.Auth, input.Limit, input.Offset, nil, &input.ID)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, huma.Error401Unauthorized(string(auth_error.Reason))
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusBadRequest:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			default:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /jwts/user/{id}")
			return nil, huma.Error400BadRequest("Bad request, try again later")
		}
	}

	res := &schemas.GetAll_Res[schemas.JWT_Descriptive]{
		Body:   *result,
		Status: http.StatusOK,
	}

	return res, nil
}

func GetOneByID_Handler(ctx context.Context, input *GetJWTByID_Req) (*GetJWTByID_Res, error) {
	result, err := GetOneByID_Service(ctx, input)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, huma.Error401Unauthorized(string(auth_error.Reason))
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusNotFound:
				return nil, huma.Error404NotFound("JWT's not found")
			case http.StatusBadRequest:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			default:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /jwts/{id}")
			return nil, huma.Error400BadRequest("Bad request, try again later")
		}
	}
	res := &GetJWTByID_Res{
		Body:   *result,
		Status: http.StatusOK,
	}

	return res, nil
}

func UpdateOneByID_Handler(ctx context.Context, input *UpdateOne_Req) (*schemas.Update_Res, error) {
	err := UpdateOneByID_Service(ctx, input)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, huma.Error401Unauthorized(string(auth_error.Reason))
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusNotFound:
				return nil, huma.Error404NotFound("JWT's not found")
			case http.StatusBadRequest:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			default:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /jwts/{id}")
			return nil, huma.Error400BadRequest("Bad request, try again later")
		}
	}

	return &schemas.Update_Res{Status: http.StatusNoContent}, nil
}

func BanOneByID_Handler(ctx context.Context, input *BanJWT_Req) (*schemas.Update_Res, error) {
	new_input := &UpdateOne_Req{}
	new_input.Auth = input.Auth
	new_input.ID = input.ID
	new_input.Body = UpdateOne_Req_Body{}
	is_banned := true
	new_input.Body.IsBanned = &is_banned
	err := UpdateOneByID_Service(ctx, new_input)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, huma.Error401Unauthorized(string(auth_error.Reason))
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusNotFound:
				return nil, huma.Error404NotFound("JWT's not found")
			case http.StatusBadRequest:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			default:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /jwts/{id}/ban")
			return nil, huma.Error400BadRequest("Bad request, try again later")
		}
	}

	return &schemas.Update_Res{Status: http.StatusNoContent}, nil
}

func BanJWTsByFamily_Handler(ctx context.Context, input *BanJWTsWithFilters_Req) (*schemas.Update_Res, error) {
	err := BanJWTsWithFilters_Service(ctx, input.Auth, &input.ID, nil)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, huma.Error401Unauthorized(string(auth_error.Reason))
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusNotFound:
				return nil, huma.Error404NotFound("JWT's not found")
			case http.StatusBadRequest:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			default:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /jwts/family/{id}/ban")
			return nil, huma.Error400BadRequest("Bad request, try again later")
		}
	}

	return &schemas.Update_Res{Status: http.StatusNoContent}, nil
}

func BanJWTsByUser_Handler(ctx context.Context, input *BanJWTsWithFilters_Req) (*schemas.Update_Res, error) {
	err := BanJWTsWithFilters_Service(ctx, input.Auth, nil, &input.ID)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, huma.Error401Unauthorized(string(auth_error.Reason))
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusNotFound:
				return nil, huma.Error404NotFound("JWT's not found")
			case http.StatusBadRequest:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			default:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /jwts/user/{id}/ban")
			return nil, huma.Error400BadRequest("Bad request, try again later")
		}
	}

	return &schemas.Update_Res{Status: http.StatusNoContent}, nil
}

func DeleteOneByID_Handler(ctx context.Context, input *DeleteOne_Req) (*schemas.Delete_Res, error) {
	err := DeleteOneByID_Service(ctx, input)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, huma.Error401Unauthorized(string(auth_error.Reason))
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusNotFound:
				return nil, huma.Error404NotFound("JWT's not found")
			case http.StatusBadRequest:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			default:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in DELETE /jwts/{id}")
			return nil, huma.Error400BadRequest("Bad request, try again later")
		}
	}

	return &schemas.Delete_Res{Status: http.StatusNoContent}, nil
}

func Cleanup_Handler(ctx context.Context, input *Cleanup_Req) (*schemas.Delete_Res, error) {
	err := Cleanup_Service(ctx, input)
	if err != nil {
		if auth_error, ok := err.(*errs.AuthError); ok {
			return nil, huma.Error401Unauthorized(string(auth_error.Reason))
		}
		if api_error, ok := err.(*errs.APIError); ok {
			switch api_error.Status {
			case http.StatusBadRequest:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			default:
				return nil, huma.Error400BadRequest("Bad request, try again later")
			}
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "router", Err: err}
			logger.Error().Err(api_error).Msg("Error in DELETE /jwts/cleanup")
			return nil, huma.Error400BadRequest("Bad request, try again later")
		}
	}

	return &schemas.Delete_Res{Status: http.StatusNoContent}, nil
}
