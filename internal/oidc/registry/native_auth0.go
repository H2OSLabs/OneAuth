package registry

func init() {
	Register(TypeMeta{
		Type: "auth0", DisplayName: "Auth0", DisplayNameEN: "Auth0",
		Group: GroupNative, KratosVersion: "v25.4.0", LastSyncedAt: "2026-05-09",
		DefaultMapper: "kratos/mappers/oidc.auth0.jsonnet",
		Fields: []FieldSpec{
			{Name: "client_id", Label: "Client ID", LabelEN: "Client ID", Type: "string", Required: true},
			{Name: "client_secret", Label: "Client Secret", LabelEN: "Client Secret", Type: "secret", Required: true, Sensitive: true},
			{Name: "issuer_url", Label: "Issuer URL", LabelEN: "Issuer URL", Type: "url", Required: true,
				Help: "形如 https://your-tenant.auth0.com", HelpEN: "Format: https://your-tenant.auth0.com"},
			{Name: "scopes", Label: "Scopes", LabelEN: "Scopes", Type: "string", Default: "openid email profile"},
		},
	})
}
