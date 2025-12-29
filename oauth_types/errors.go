package oauthtypes

type OAuthError string

func (e OAuthError) Error() string {
	return string(e)
}

const (

	//    The request is missing a required parameter, includes an
	//    unsupported parameter value (other than grant type),
	//    repeats a parameter, includes multiple credentials,
	//    utilizes more than one mechanism for authenticating the
	//    client, or is otherwise malformed.
	ErrTokenInvalidRequest = OAuthError("invalid_request")

	//    Client authentication failed (e.g., unknown client, no
	//    client authentication included, or unsupported
	//    authentication method).  The authorization server MAY
	//    return an HTTP 401 (Unauthorized) status code to indicate
	//    which HTTP authentication schemes are supported.  If the
	//    client attempted to authenticate via the "Authorization"
	//    request header field, the authorization server MUST
	//    respond with an HTTP 401 (Unauthorized) status code and
	//    include the "WWW-Authenticate" response header field
	//    matching the authentication scheme used by the client.
	ErrTokenInvalidClient = OAuthError("invalid_client")

	//    The provided authorization grant (e.g., authorization
	//    code, resource owner credentials) or refresh token is
	//    invalid, expired, revoked, does not match the redirection
	//    URI used in the authorization request, or was issued to
	//    another client.
	ErrTokenInvalidGrant = OAuthError("invalid_grant")

	//    The authenticated client is not authorized to use this
	//    authorization grant type.
	ErrTokenUnauthorizedClient = OAuthError("unauthorized_client")

	//    The authorization grant type is not supported by the
	//    authorization server.
	ErrTokenUnsupportedGrantType = OAuthError("unsupported_grant_type")

	//    The requested scope is invalid, unknown, malformed, or
	//    exceeds the scope granted by the resource owner.
	ErrTokenInvalidScope = OAuthError("invalid_scope")

	//    The client is not authorized to request an authorization
	//    code using this method.
	ErrTokenAuthorizationUnauthorizedClient = OAuthError("unauthorized_client")

	//    The resource owner or authorization server denied the
	//    request.
	ErrAuthorizationAccessDenied = OAuthError("access_denied")

	//    The authorization server does not support obtaining an
	//    authorization code using this method.
	ErrAuthorizationUnsupportedResponseType = OAuthError("unsupported_response_type")

	ErrAuthorizationInvalidScope = OAuthError("invalid_scope")
	//    The requested scope is invalid, unknown, or malformed.

	ErrAuthorizationServerError = OAuthError("server_error")
	//    The authorization server encountered an unexpected
	//    condition that prevented it from fulfilling the request.
	//    (This error code is needed because a 500 Internal Server
	//    Error HTTP status code cannot be returned to the client
	//    via an HTTP redirect.)

	ErrAuthorizationTemporarilyUnavailable = OAuthError("temporarily_unavailable")
	//    The authorization server is currently unable to handle
	//    the request due to a temporary overloading or maintenance
	//    of the server.  (This error code is needed because a 503
	//    Service Unavailable HTTP status code cannot be returned
	//    to the client via an HTTP redirect.)

)
