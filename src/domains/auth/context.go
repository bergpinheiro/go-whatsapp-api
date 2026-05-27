package auth

import "context"

type authContextKey struct{}

func WithAuthContext(ctx context.Context, authCtx *AuthContext) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if authCtx == nil {
		return ctx
	}
	return context.WithValue(ctx, authContextKey{}, authCtx)
}

func FromContext(ctx context.Context) (*AuthContext, bool) {
	if ctx == nil {
		return nil, false
	}
	value := ctx.Value(authContextKey{})
	if value == nil {
		return nil, false
	}
	authCtx, ok := value.(*AuthContext)
	return authCtx, ok
}

func MustFromContext(ctx context.Context) *AuthContext {
	authCtx, ok := FromContext(ctx)
	if !ok || authCtx == nil {
		return nil
	}
	return authCtx
}

func (a *AuthContext) IsGlobal() bool {
	return a != nil && a.KeyType == KeyTypeGlobal
}

func (a *AuthContext) IsAccount() bool {
	return a != nil && a.KeyType == KeyTypeAccount
}

func (a *AuthContext) IsSession() bool {
	return a != nil && a.KeyType == KeyTypeSession
}
