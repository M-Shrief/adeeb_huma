package users

import (
	"adeeb_huma/components/users/jwts"
	"adeeb_huma/database"
	"adeeb_huma/internal/auth"
	"adeeb_huma/internal/errs"
	"adeeb_huma/internal/logger"
	"adeeb_huma/schemas"
	"context"
	"net/http"
)

func GetAll_Service(input *GetAllUsers_Req) (*schemas.GetAll_Res_Body[schemas.User_Descriptive], error) {
	_, err := auth.VerifyingAdminUser(input.Auth[7:], auth.OPEnum_Read, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return nil, err
	}

	result, err := GetAll_Repository(&input.GetAll_Req)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /users")
			return nil, api_error
		}
	}
	return result, nil
}

func GetCurrentUser_Service(ctx context.Context, input *GetCurrentUser_Req) (*schemas.User_Descriptive, error) {
	claims, err := auth.VerifyingNormalUser(input.Auth[7:], auth.OPEnum_Read, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return nil, err
	}

	result, err := GetOne_Repository(ctx, claims.User.ID.String())
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /users/me")
			return nil, api_error
		}
	}
	return result, nil
}

func GetOneById_Service(ctx context.Context, input *GetUserByID_Req) (*schemas.User_Descriptive, error) {
	_, err := auth.VerifyingAdminUser(input.Auth[7:], auth.OPEnum_Read, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return nil, err
	}

	result, err := GetOne_Repository(ctx, input.ID.String())
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in GET /users/{id}")
			return nil, api_error
		}
	}
	return result, nil
}

func Signup_Service(ctx context.Context, input *Signup_Req) (res_body *UserAuthorized_Res_Body, refresh_token *string, err error) {
	user, err := Signup_Repository(ctx, input)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, nil, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in POST /users/signup")
			return nil, nil, api_error
		}
	}

	var claims_userField schemas.Claims_UserField
	claims_userField.ID = user.ID
	claims_userField.Username = user.Username
	claims_userField.Roles = user.Roles
	access_token, refresh_token, err := jwts.NewTokens_Service(ctx, claims_userField, nil)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, nil, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in POST /users/signup")
			return nil, nil, api_error
		}
	}
	return &UserAuthorized_Res_Body{*user, *access_token}, refresh_token, nil
}

func Login_Service(ctx context.Context, input *Login_Req) (res_body *UserAuthorized_Res_Body, refresh_token *string, err error) {
	user, err := GetOneForLogin_Repository(ctx, input)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, nil, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in POST /users/login")
			return nil, nil, api_error
		}
	}

	err = auth.VerifyPassword(input.Body.Password, user.Password)
	if err != nil {
		err := &errs.AuthError{}
		err.CausedIn = errs.CausedIn_Service
		err.Reason = errs.AuthError_ReasonEnum_InvalidPass
		return nil, nil, err
	}

	var claims_userField schemas.Claims_UserField
	claims_userField.ID = user.ID
	claims_userField.Username = user.Username
	claims_userField.Roles = user.Roles
	access_token, refresh_token, err := jwts.NewTokens_Service(ctx, claims_userField, nil)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return nil, nil, api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in POST /users/login")
			return nil, nil, api_error
		}
	}
	return &UserAuthorized_Res_Body{DBModel_To_ResSchema(*user), *access_token}, refresh_token, nil
}

func UpdateCurrentUser_Service(ctx context.Context, input *UpdateCurrentUser_Req) error {
	claims, err := auth.VerifyingNormalUser(input.Auth[7:], auth.OPEnum_Write, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return err
	}

	err = UpdateCurrentUser_Repository(ctx, claims.User.ID.String(), input)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /users/me")
			return api_error
		}
	}
	return nil
}

func UpdateUserById_Service(ctx context.Context, input *UpdateUserByID_Req) error {
	_, err := auth.VerifyingAdminUser(input.Auth[7:], auth.OPEnum_Write, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return err
	}

	err = UpdateUserById_Repository(ctx, input)
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /users/{id}")
			return api_error
		}
	}

	return nil
}

func BanUserById_Service(ctx context.Context, input *BanUserByID_Req) error {
	_, err := auth.VerifyingAdminUser(input.Auth[7:], auth.OPEnum_Write, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return err
	}

	err = BanUserByID_Repository(ctx, input.ID.String())
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /users/{id}/ban")
			return api_error
		}
	}
	return nil
}

func DeleteCurrentUser_Service(ctx context.Context, input *DeleteCurrentUser_Req) error {
	claims, err := auth.VerifyingNormalUser(input.Auth[7:], auth.OPEnum_Write, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return err
	}

	err = jwts.DeleteUserJWTs_Repository(ctx, claims.User.ID.String())
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /users/me")
			return api_error
		}
	}

	err = DeleteOne_Repository(ctx, claims.User.ID.String())
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in DELETE /users/me")
			return api_error
		}
	}
	return nil
}

func DeleteUserByID_Service(ctx context.Context, input *DeleteUserByID_Req) error {
	_, err := auth.VerifyingAdminUser(input.Auth[7:], auth.OPEnum_Write, errs.CausedIn_Service, database.TokenTypeEnum_Access)
	if err != nil {
		return err
	}

	err = jwts.DeleteUserJWTs_Repository(ctx, input.ID.String())
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in PUT /users/{id}")
			return api_error
		}
	}

	err = DeleteOne_Repository(ctx, input.ID.String())
	if err != nil {
		if api_error, ok := err.(*errs.APIError); ok {
			return api_error
		} else {
			api_error := &errs.APIError{Status: http.StatusBadRequest, CausedIn: "service", Err: err}
			logger.Error().Err(api_error).Msg("Error in DELETE /users/{id}")
			return api_error
		}
	}
	return nil
}
