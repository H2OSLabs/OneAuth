package registry

func init() {
	Register(TypeMeta{
		Type:          "google",
		DisplayName:   "Google",
		DisplayNameEN: "Google",
		Group:         GroupNative,
		KratosVersion: "v25.4.0",
		LastSyncedAt:  "2026-05-09",
		DefaultMapper: "kratos/mappers/oidc.google.jsonnet",
		Fields: []FieldSpec{
			{Name: "client_id", Label: "Client ID", LabelEN: "Client ID", Type: "string", Required: true,
				Help: "形如 xxx.apps.googleusercontent.com", HelpEN: "Format: xxx.apps.googleusercontent.com"},
			{Name: "client_secret", Label: "Client Secret", LabelEN: "Client Secret", Type: "secret", Required: true, Sensitive: true},
			{Name: "scopes", Label: "Scopes", LabelEN: "Scopes", Type: "string", Default: "email profile"},
		},
	})
}
