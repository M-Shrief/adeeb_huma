package auth

import (
	"adeeb_huma/database"
	"adeeb_huma/internal/errs"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

// A middleware used to check if adminstrator authority in WRITE operations in domain components,
// like: POST/PUT/DELETE operations in adeebs, poems component...etc
func VerifyAdminstratorMiddleware(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		auth_header := ctx.Header("Authorization")

		if len(auth_header) < 10 {
			// Condition met: Stop request and return error response
			huma.WriteErr(api, ctx, http.StatusUnauthorized, string(errs.AuthError_ReasonEnum_Header))
			return
		}

		claims, err := VerifyJWT(auth_header[7:], database.TokenTypeEnum_Access)
		if err != nil {
			huma.WriteErr(api, ctx, http.StatusUnauthorized, err.Error())
			return
		}

		is_adminstrator := CheckAdminPermissions(*claims.Permissions, OPEnum_Read)
		if is_adminstrator == false {
			huma.WriteErr(api, ctx, http.StatusUnauthorized, string(errs.AuthError_ReasonEnum_PERM))
			return
		}

		// Condition not met: Continue to next middleware/handler
		next(ctx)
	}
}

// // The same middleware but for Chi
// func VerifyAdminstratorMiddleware() func(http.Handler) http.Handler {
// 	return func(next http.Handler) http.Handler {
// 		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 			auth_header := r.Header.Get("Authorization")

// 			jwt_claims, err := VerifyJWT(auth_header)
// 			if err != nil {
// 				// Condition met: Stop request and return response
// 				http.Error(w, "Not Authorizaed", http.StatusUnauthorized)
// 				return // Crucial: Do not call next.ServeHTTP()
// 			}
// 			user_permissions, err := utils.InterfaceToStringSlice(jwt_claims["permissions"])
// 			if err != nil {
// 				http.Error(w, "Not Authorizaed", http.StatusUnauthorized)
// 				return
// 			}

// 			is_adminstrator := CheckAdminstration(user_permissions, OPEnum_Read)
// 			if is_adminstrator == false {
// 				http.Error(w, "Not Authorizaed", http.StatusUnauthorized)
// 				return
// 			}

// 			// Condition not met: Continue to the next handler
// 			next.ServeHTTP(w, r)
// 		})
// 	}
// }
