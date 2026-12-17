package i18n

func init() {
	register("tr", map[string]string{
		"login.title":      "Giriş",
		"login.welcome":    "Oturum açın",
		"login.lede":       "Ekip hesabınızın kullanıcı adını ve parolasını girin.",
		"login.showPw":     "Şifreyi göster/gizle",
		"login.caps":       "Caps Lock açık",
		"login.lockedWait": "saniye sonra tekrar deneyin.",
		"login.session":    "Oturum başlatılamadı. Lütfen tekrar deneyin.",
		"login.signingIn":  "Doğrulanıyor…",
	})
	register("en", map[string]string{
		"login.title":      "Sign in",
		"login.welcome":    "Sign in",
		"login.lede":       "Enter the username and password for your team account.",
		"login.showPw":     "Show/hide password",
		"login.caps":       "Caps Lock is on",
		"login.lockedWait": "seconds before trying again.",
		"login.session":    "Could not start a session. Please try again.",
		"login.signingIn":  "Verifying…",
	})
}
