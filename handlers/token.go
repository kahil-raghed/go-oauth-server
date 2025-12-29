package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	oauthtypes "github.com/kahil-raghed/go-oauth-server/oauth_types"
)

type TokenHandler struct {
	authenticator oauthtypes.ClientAuthenticator
}

func (h *TokenHandler) ServeHTTP(res http.ResponseWriter, req *http.Request) {

	authOk := h.authClient(res, req)

	if !authOk {
		writejson(res, &oauthtypes.OAuthErrorResonse{
			OAuthError:       oauthtypes.ErrTokenInvalidClient,
			Status:           http.StatusUnauthorized,
			ErrorDescription: "Client authentication failed",
		})
		return
	}

	err := req.ParseForm()
	if err != nil {

		writejson(
			res,
			&oauthtypes.OAuthErrorResonse{
				OAuthError:       oauthtypes.ErrTokenInvalidRequest,
				ErrorDescription: "failed to parse request body",
			},
		)
	}

}

func (h *TokenHandler) authClient(res http.ResponseWriter, req *http.Request) bool {

	var authHeader = req.Header.Get("Authorization")

	if authHeader == "" {
		return h.authenticator.Authenticate(req)
	}

	username, password, ok := req.BasicAuth()

	if ok {
		return h.authenticator.BasicAuth(username, password)
	}

	schema, credentials, ok := h.processAuthHeader(authHeader)
	if !ok {
		return false
	}

	ok = h.authenticator.AuthWithSchema(schema, credentials)
	if !ok {
		res.Header().Set("WWW-Authenticate", fmt.Sprintf("%s realm=\"%s\"", schema, "oauth server"))
	}
	return ok
}

func (h *TokenHandler) processAuthHeader(header string) (string, string, bool) {
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 {
		return "", "", false
	}

	return parts[0], parts[1], false
}

func writejson(res http.ResponseWriter, data any) {

	var status int = http.StatusOK

	if err, ok := data.(*oauthtypes.OAuthErrorResonse); ok {
		if err.Status == 0 {
			status = http.StatusBadRequest
		} else {
			status = err.Status
		}
	}

	res.Header().Set("Content-Type", "application/json")
	res.Header().Set("Cache-Control", "no-store")
	res.WriteHeader(status)
	bytes, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}
	res.Write(bytes)
}
