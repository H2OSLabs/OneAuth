package registry

func init() {
	Register(TypeMeta{
		Type: "jackson", DisplayName: "BoxyHQ Jackson (SAML)", DisplayNameEN: "BoxyHQ Jackson (SAML)",
		Group: GroupNative, KratosVersion: "v25.4.0", LastSyncedAt: "2026-05-09",
		DefaultMapper: "kratos/mappers/oidc.jackson.jsonnet",
		Fields: []FieldSpec{
			{Name: "client_id", Label: "Client ID", LabelEN: "Client ID", Type: "string", Required: true},
			{Name: "client_secret", Label: "Client Secret", LabelEN: "Client Secret", Type: "secret", Required: true, Sensitive: true},
			{Name: "issuer_url", Label: "Issuer URL", LabelEN: "Issuer URL", Type: "url", Required: true,
				Help: "Jackson 实例的根 URL", HelpEN: "Root URL of your Jackson instance"},
			{Name: "scopes", Label: "Scopes", LabelEN: "Scopes", Type: "string", Default: "openid email profile"},
		},
	})
}
