package oauthtypes

type OAuthErrorResonse struct {
	OAuthError       OAuthError `json:"error"`
	ErrorDescription string     `json:"error_description,omitempty"`
	ErrorURI         string     `json:"error_uri,omitempty"`
	Status           int        `json:"_"`
}

func (o *OAuthErrorResonse) Error() string {
	return string(o.OAuthError)
}
