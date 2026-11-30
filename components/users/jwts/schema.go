package jwts

import (
	"adeeb_huma/database"
	"adeeb_huma/schemas"
	"net/http"
)

type OneJWT struct {
	schemas.JWT_Descriptive
	User schemas.User_Descriptive
}

type GetAllJWTs_Req struct {
	schemas.GetAll_Req
	schemas.AuthHeader
}

type GetAllJWTsWithFilters_Req struct {
	schemas.GetAll_Req
	schemas.IDPath
	schemas.AuthHeader
}

type JWTsWithTotalCount struct {
	database.JWT
	TotalCount int64 `json:"total_count"`
}

type GetJWTByID_Req struct {
	schemas.AuthHeader
	schemas.IDPath
}
type GetJWTByID_Res struct {
	Body   OneJWT
	Status int
}
type Refresh_Req struct {
	RefreshToken http.Cookie `cookie:"refresh_token"`
}

type Refresh_Res struct {
	SetCookie http.Cookie `header:"Set-Cookie"`
	Body      Refresh_Res_Body
	Status    int
}
type Refresh_Res_Body struct {
	AccessToken string `json:"access_token"`
}

type UpdateOne_Req_Body struct {
	schemas.FamilyIDField_Optional
	schemas.TokenTypeField_Optional
	schemas.UsedField_Optional
	schemas.IsBannedField_Optional
	schemas.ExpField_Optional
	schemas.IatField_Optional
	// Relations
	schemas.UserIDField_Optional
}

type UpdateOne_Req struct {
	schemas.IDPath
	schemas.AuthHeader
	Body UpdateOne_Req_Body
}

type BanJWT_Req struct {
	schemas.IDPath
	schemas.AuthHeader
}

type BanJWTsWithFilters_Req struct {
	schemas.IDPath
	schemas.AuthHeader
}

type DeleteOne_Req struct {
	schemas.AuthHeader
	schemas.IDPath
}

type Cleanup_Req struct {
	schemas.AuthHeader
}

func DistillDBModelsWithCount(models_with_count []JWTsWithTotalCount) ([]schemas.JWT_Descriptive, int64) {
	// Because we embed structs we can't assign values to fields directly without a lot of boilerplate.
	// So we define the variable and it's type, then assign each field alone.
	var jwts []schemas.JWT_Descriptive
	var total_count int64
	for i, model := range models_with_count {
		var jwt schemas.JWT_Descriptive
		jwt.JTI = model.JTI
		jwt.FamilyID = model.FamilyID
		jwt.TokenType = model.TokenType
		jwt.Used = model.Used
		jwt.IsBanned = model.IsBanned
		jwt.Exp = model.Exp
		jwt.Iat = model.Iat
		jwt.UserID = model.UserID
		jwts = append(jwts, jwt)
		if i == 0 {
			total_count = model.TotalCount
		}
	}
	return jwts, total_count
}
