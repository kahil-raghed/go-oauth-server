package oauthtypes

import "net/http"

type ClientAuthenticator interface {
	// OAuth server must support basic authentication
	BasicAuth(clientId string, clientSecret string) bool

	// custom authentication
	Authenticate(req *http.Request) bool

	AuthWithSchema(schema string, credentials string) bool
}
