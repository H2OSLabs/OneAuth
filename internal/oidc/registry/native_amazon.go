package registry

func init() {
	Register(TypeMeta{
		Type: "amazon", DisplayName: "Amazon (LWA)", DisplayNameEN: "Amazon (LWA)",
		Group: GroupNative, KratosVersion: "v25.4.0", LastSyncedAt: "2026-05-09",
		DefaultMapper: "kratos/mappers/oidc.amazon.jsonnet",
		Fields: []FieldSpec{
			{Name: "client_id", Label: "Client ID", LabelEN: "Client ID", Type: "string", Required: true},
			{Name: "client_secret", Label: "Client Secret", LabelEN: "Client Secret", Type: "secret", Required: true, Sensitive: true},
			{Name: "scopes", Label: "Scopes", LabelEN: "Scopes", Type: "string", Default: "profile"},
		},
	})
}
