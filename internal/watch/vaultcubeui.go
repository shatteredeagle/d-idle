package watch

import "net/http"

// VaultCubeScript is the page module of the vault's Horadric Cube panel (web/vault-cube.js, card cubeui); mounted with
// the Vault page.
const VaultCubeScript = "/watch/vault-cube.js"

// VaultCubeAsset serves VaultCubeScript.
func VaultCubeAsset() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := webFS.ReadFile("web/vault-cube.js")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		serveAsset(w, r, "vault-cube.js", b, func(w http.ResponseWriter) { pactHdr(w, "text/javascript; charset=utf-8") })
	})
}
