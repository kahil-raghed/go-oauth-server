package oauthtypes

import "net/http"

type Server interface {
	http.Handler
}

type ConfigBuilder interface {
	RegisterGrantType(grantType GrantType, grantTypeHandler GrantTypeHandler) ConfigBuilder
}
