package auth

import (
	"adeeb_huma/database"
	"adeeb_huma/schemas"
	"net/http"

	"github.com/google/uuid"
)

func CheckAdminPermissions(user_permissions []string, op OPEnum) bool {
	authorized_list := []string{
		CreatePermission(database.RoleEnum_Management, op),
		CreatePermission(database.RoleEnum_DBA, op),
		CreatePermission(database.RoleEnum_Analytics, op),
	}

	is_adminstrator := CheckIfPermitted(authorized_list, user_permissions, op)
	return is_adminstrator
}

func CheckItemOwnership(item_owner_id *uuid.UUID, claims schemas.Claims) bool {
	if item_owner_id == nil {
		return false
	}
	if item_owner_id != &claims.User.ID {
		return false
	}
	return true
}

func NewRefreshCookie(refresh_token string, refresh_route_path string) http.Cookie {
	return http.Cookie{
		Name:     "refresh_token",
		Value:    refresh_token,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		Path:     refresh_route_path,
		MaxAge:   int(REFRESH_EXP_IN_MIN.Seconds()),
	}
}
