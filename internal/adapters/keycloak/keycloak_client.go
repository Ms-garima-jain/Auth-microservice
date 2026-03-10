package keycloak

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/Nerzal/gocloak/v13"
	"github.com/golang-jwt/jwt/v5"
	"github.com/username/stretus-auth-service/internal/domain"
)

type KeycloakAdapter struct {
	client       gocloak.GoCloak // ← Interface  we   dont  use  pointer  because   get gropus  is  only  available in interface
	clientID     string
	clientSecret string
	realm        string
}

func NewKeycloakAdapter(
	url, clientID, secret, realm string) *KeycloakAdapter {
	return &KeycloakAdapter{
		client:       *gocloak.NewClient(url),
		clientID:     clientID,
		clientSecret: secret,
		realm:        realm,
	}
}

type KeycloakClaims struct {
	ResourceAccess map[string]struct {
		Roles []string `json:"roles"`
	} `json:"resource_access"`
	RealmAccess struct {
		Roles []string `json:"roles"`
	} `json:"realm_access"`
	PreferredUsername string `json:"preferred_username"`
	Email             string `json:"email"`
	jwt.RegisteredClaims
}

func (r *KeycloakAdapter) Authenticate(
	ctx context.Context,
	username, password string) (*domain.TokenResponse, error) {

	resp, err := r.client.GetToken(ctx, r.realm,
		gocloak.TokenOptions{
			ClientID:     &r.clientID,
			ClientSecret: &r.clientSecret,
			GrantType:    gocloak.StringP("password"),
			Username:     &username,
			Password:     &password,
			Scope:        gocloak.StringP("openid offline_access"),
		})
	if err != nil {
		return nil, err
	}

	return &domain.TokenResponse{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
		ExpiresIn:    resp.ExpiresIn,
		TokenType:    resp.TokenType,
	}, nil
}

func (k *KeycloakAdapter) ValidateToken(
	ctx context.Context,
	accessToken string) (*domain.User, error) {

	token, _, err := new(jwt.Parser).ParseUnverified(
		accessToken, &KeycloakClaims{})
	if err != nil {
		return nil, fmt.Errorf(
			"invalid token format: %v", err)
	}

	claims, ok := token.Claims.(*KeycloakClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	rptResult, err := k.client.RetrospectToken(
		ctx, accessToken,
		k.clientID, k.clientSecret, k.realm)
	if err != nil || rptResult.Active == nil ||
		!*rptResult.Active {
		return nil, errors.New(
			"token is expired or revoked")
	}

	user := &domain.User{
		ID:          claims.Subject,
		Username:    claims.PreferredUsername,
		Email:       claims.Email,
		Roles:       claims.RealmAccess.Roles,
		Permissions: claims.RealmAccess.Roles,
	}

	fmt.Printf("✅ User %s validated\n", user.Username)
	return user, nil
}

func (k *KeycloakAdapter) RegisterUser(
	ctx context.Context,
	req domain.RegisterRequest) (string, error) {

	// Step 1 - Admin Token
	token, err := k.client.LoginAdmin(
		ctx,
		os.Getenv("KEYCLOAK_ADMIN_USERNAME"),
		os.Getenv("KEYCLOAK_ADMIN_PASSWORD"),
		"master")

	if err != nil {
		fmt.Printf("❌ Admin login failed: %v\n", err)
		return "", err
	}
	fmt.Println("✅ Admin login success")

	// Step 2 - User Banao
	userID, err := k.client.CreateUser(
		ctx, token.AccessToken, k.realm,
		gocloak.User{
			Username: gocloak.StringP(req.Username),
			Email:    gocloak.StringP(req.Email),
			Enabled:  gocloak.BoolP(true),
			Attributes: &map[string][]string{
				"signup_stage": {"1"},
			},
			Credentials: &[]gocloak.CredentialRepresentation{
				{
					Type:      gocloak.StringP("password"),
					Value:     gocloak.StringP(req.Password),
					Temporary: gocloak.BoolP(false),
				},
			},
		})
	if err != nil {
		fmt.Printf("❌ User creation failed: %v\n", err)
		return "", err
	}
	fmt.Printf("✅ User created: %s\n", userID)

	// Step 3 - Default "User" Role Assign
	role, err := k.client.GetRealmRole(
		ctx, token.AccessToken,
		k.realm, "User")
	if err != nil {
		fmt.Printf("❌ Role not found: %v\n", err)
		return "", err
	}
	fmt.Println("✅ Role found")

	err = k.client.AddRealmRoleToUser(
		ctx, token.AccessToken,
		k.realm, userID,
		[]gocloak.Role{*role})
	if err != nil {
		fmt.Printf("❌ Role assign failed: %v\n", err)
		return "", err
	}
	fmt.Println("✅ Role assigned")

	// Step 4 - Default "Users" Group Assign
	groups, err := k.client.GetGroups(
		ctx, token.AccessToken, k.realm,
		gocloak.GetGroupsParams{
			Search: gocloak.StringP("Users"),
		})
	if err != nil {
		fmt.Printf("❌ Group search failed: %v\n", err)
		return "", err
	}
	fmt.Println("✅ Group found")

	if len(groups) > 0 {
		err = k.client.AddUserToGroup(
			ctx, token.AccessToken,
			k.realm, userID,
			*groups[0].ID)
		if err != nil {
			fmt.Printf("❌ Group assign failed: %v\n", err)
			return "", err
		}
		fmt.Println("✅ Group assigned")
	}

	return userID, nil
}

// func (k *KeycloakAdapter) ExchangeGoogleCode(
// 	ctx context.Context,
// 	code string) (*domain.GoogleCallbackResponse, error) {

// 	token, err := k.client.GetToken(ctx, k.realm,
// 		gocloak.TokenOptions{
// 			ClientID:     &k.clientID,
// 			ClientSecret: &k.clientSecret,
// 			GrantType:    gocloak.StringP("authorization_code"),
// 			Code:         &code,
// 			RedirectURI: gocloak.StringP(
// 				"http://localhost:8000/callback"),
// 		})
// 	if err != nil {
// 		return nil, err
// 	}

// 	userInfo, err := k.client.GetUserInfo(
// 		ctx, token.AccessToken, k.realm)
// 	if err != nil {
// 		return nil, err
// 	}

// 	user, err := k.ValidateToken(ctx, token.AccessToken)
// 	if err != nil {
// 		return nil, err
// 	}

// 	needsRole := len(user.Roles) == 0

// 	return &domain.GoogleCallbackResponse{
// 		AccessToken:  token.AccessToken,
// 		RefreshToken: token.RefreshToken,
// 		UserID:       *userInfo.Sub,
// 		Email:        *userInfo.Email,
// 		NeedsRole:    needsRole,
// 	}, nil
// }

func (k *KeycloakAdapter) ExchangeGoogleCode(
	ctx context.Context,
	code string) (*domain.GoogleCallbackResponse, error) {

	// Step 1 - Token Lo
	token, err := k.client.GetToken(ctx, k.realm,
		gocloak.TokenOptions{
			ClientID:     &k.clientID,
			ClientSecret: &k.clientSecret,
			GrantType:    gocloak.StringP("authorization_code"),
			Code:         &code,
			RedirectURI: gocloak.StringP(
				os.Getenv("GOOGLE_REDIRECT_URL")),
		})
	if err != nil {
		fmt.Printf("❌ Token exchange failed: %v\n", err)
		return nil, err
	}
	fmt.Println("✅ Token exchange success")

	// Step 2 - User Info Lo
	userInfo, err := k.client.GetUserInfo(
		ctx, token.AccessToken, k.realm)
	if err != nil {
		fmt.Printf("❌ User info failed: %v\n", err)
		return nil, err
	}
	fmt.Println("✅ User info fetched")

	// Step 3 - Validate Token
	user, err := k.ValidateToken(ctx, token.AccessToken)
	if err != nil {
		fmt.Printf("❌ Validate token failed: %v\n", err)
		return nil, err
	}
	fmt.Println("✅ Token validated")

	// Step 4 - Admin Token Lo
	adminToken, err := k.client.LoginAdmin(
		ctx,
		os.Getenv("KEYCLOAK_ADMIN_USERNAME"),
		os.Getenv("KEYCLOAK_ADMIN_PASSWORD"),
		"master")

	if err != nil {
		fmt.Printf("❌ Admin login failed: %v\n", err)
		return nil, err
	}
	fmt.Println("✅ Admin login success")

	// Step 5 - Check Karo Real Permissions Hain Ya Nahi
	hasRealPermissions := false
	for _, role := range user.Roles {
		if role != "offline_access" &&
			role != "default-roles-stretus-realm" &&
			role != "uma_authorization" &&
			role != "User" {
			hasRealPermissions = true
			break
		}
	}
	fmt.Printf("Has real permissions: %v\n", hasRealPermissions)

	// Step 6 - Permissions Nahi Hain Toh Assign Karo
	if !hasRealPermissions {
		fmt.Println("Assigning default Users group...")

		// Role assign karo
		defaultRole, err := k.client.GetRealmRole(
			ctx, adminToken.AccessToken,
			k.realm, "User")
		if err != nil {
			fmt.Printf("❌ Role not found: %v\n", err)
		} else {
			k.client.AddRealmRoleToUser(
				ctx, adminToken.AccessToken,
				k.realm, *userInfo.Sub,
				[]gocloak.Role{*defaultRole})
			fmt.Println("✅ Default role assigned")
		}

		// Group assign karo
		groups, err := k.client.GetGroups(
			ctx, adminToken.AccessToken, k.realm,
			gocloak.GetGroupsParams{
				Search: gocloak.StringP("Users"),
			})
		if err != nil {
			fmt.Printf("❌ Group not found: %v\n", err)
		} else if len(groups) > 0 {
			k.client.AddUserToGroup(
				ctx, adminToken.AccessToken,
				k.realm, *userInfo.Sub,
				*groups[0].ID)
			fmt.Println("✅ Default group assigned")
		}

		// Step 7 - Naya Fresh Token Lo ✅
		// Group assign hone ke baad
		// Refresh token se naya token lo
		newToken, err := k.client.RefreshToken(
			ctx,
			token.RefreshToken,
			k.clientID,
			k.clientSecret,
			k.realm)
		if err != nil {
			fmt.Printf("❌ Token refresh failed: %v\n", err)
			// Error nahi return karo
			// Purana token use karo
		} else {
			// Naya token set karo ✅
			token.AccessToken = newToken.AccessToken
			token.RefreshToken = newToken.RefreshToken
			fmt.Println("✅ New token generated")
		}
	}

	needsRole := len(user.Roles) == 0

	return &domain.GoogleCallbackResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		UserID:       *userInfo.Sub,
		Email:        *userInfo.Email,
		NeedsRole:    needsRole,
	}, nil
}

func (k *KeycloakAdapter) AssignRole(
	ctx context.Context,
	userID string,
	role string) error {

	// Step 1 - Admin Token
	token, err := k.client.LoginAdmin(
		ctx,
		os.Getenv("KEYCLOAK_ADMIN_USERNAME"),
		os.Getenv("KEYCLOAK_ADMIN_PASSWORD"),
		"master")

	if err != nil {
		fmt.Printf("❌ Admin login failed: %v\n", err)
		return err
	}

	// Step 2 - Role Dhundho
	realmRole, err := k.client.GetRealmRole(
		ctx, token.AccessToken,
		k.realm, role)
	if err != nil {
		fmt.Printf("❌ Role not found: %v\n", err)
		return err
	}

	// Step 3 - Role Assign
	err = k.client.AddRealmRoleToUser(
		ctx, token.AccessToken,
		k.realm, userID,
		[]gocloak.Role{*realmRole})
	if err != nil {
		fmt.Printf("❌ Role assign failed: %v\n", err)
		return err
	}

	// Step 4 - Group Bhi Assign
	groups, err := k.client.GetGroups(
		ctx, token.AccessToken, k.realm,
		gocloak.GetGroupsParams{
			Search: gocloak.StringP(role + "s"),
		})
	if err != nil {
		fmt.Printf("❌ Group search failed: %v\n", err)
		return err
	}

	if len(groups) > 0 {
		err = k.client.AddUserToGroup(
			ctx, token.AccessToken,
			k.realm, userID,
			*groups[0].ID)
		if err != nil {
			fmt.Printf("❌ Group assign failed: %v\n", err)
			return err
		}
		fmt.Println("✅ Group assigned")
	}

	return nil
}
func (k *KeycloakAdapter) RefreshToken(
	ctx context.Context,
	refreshToken string) (*domain.TokenResponse, error) {

	resp, err := k.client.RefreshToken(
		ctx,
		refreshToken,
		k.clientID,
		k.clientSecret,
		k.realm)
	if err != nil {
		fmt.Printf("❌ Refresh failed: %v\n", err)
		return nil, err
	}
	fmt.Println("✅ Token refreshed")

	return &domain.TokenResponse{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
		ExpiresIn:    resp.ExpiresIn,
		TokenType:    resp.TokenType,
	}, nil
}

func (k *KeycloakAdapter) Logout(
	ctx context.Context,
	refreshToken string) error {

	err := k.client.Logout(
		ctx,
		k.clientID,
		k.clientSecret,
		k.realm,
		refreshToken)
	if err != nil {
		fmt.Printf("❌ Logout failed: %v\n", err)
		return err
	}
	fmt.Println("✅ Logout success")
	return nil
}
