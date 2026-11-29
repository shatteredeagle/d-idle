package watch

import "net/http"

// The main-tab filter panel of the vault (web/vault-filter.js and .css, card vaultfilterbase): loaded by vault-shop.js when
// the panel opens; mounted with the Vault page.
const (
	VaultFilterScript = "/watch/vault-filter.js"
	VaultFilterStyle  = "/watch/vault-filter.css"
)

// VaultFilterAsset serves VaultFilterScript and VaultFilterStyle.
func VaultFilterAsset() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name, ctype := "vault-filter.js", "text/javascript; charset=utf-8"
		if r.URL.Path == VaultFilterStyle {
			name, ctype = "vault-filter.css", "text/css; charset=utf-8"
		}
		b, err := webFS.ReadFile("web/" + name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		serveAsset(w, r, name, b, func(w http.ResponseWriter) { pactHdr(w, ctype) })
	})
}
