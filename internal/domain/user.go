package domain

type User struct {
	ID          string   `json:"id"`
	Email       string   `json:"email"`
	Username    string   `json:"username"`
	Roles       []string `json:"roles"` // by   default user is  going   to   user  struct
	Permissions []string `json:"permissions"`
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
}
type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}
type GoogleCallbackResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	UserID       string `json:"user_id"`
	Email        string `json:"email"`
	NeedsRole    bool   `json:"needs_role"` //  if   there  is  a  new user then it  assign  to  default  user if  already exist  then  direct login
}

// it  is  used   in  future  now   we  are maually  doing   from  keycloack  console   and  in  future there  will be a  dashbboad  of admin  where
// user list  and  on  button click  the  api  will run	

type AssignRoleRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Role   string `json:"role"   binding:"required"`
}

// Naya Request Struct
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// in  middleware   we  are  not  using  has role  now   but  in  future     we  may  use
func (u *User) HasRole(targetRole string) bool {
	for _, role := range u.Roles {
		if role == targetRole {
			return true
		}
	}
	return false
}

// it  is  use  in middleware  to check permissions
func (u *User) HasPermission(permission string) bool {
	for _, p := range u.Permissions {
		if p == permission {
			return true
		}
	}
	return false
}
