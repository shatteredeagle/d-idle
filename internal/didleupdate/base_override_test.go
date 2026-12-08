package didleupdate

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func env(kv ...string) func(string) string {
	m := map[string]string{}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i]] = kv[i+1]
	}
	return func(k string) string { return m[k] }
}

func TestApplyBaseOffByDefaultAndWithoutDev(t *testing.T) {
	for _, e := range []func(string) string{
		env(),
		env(EnvUpdateBase, "https://drill.example"),              // no DIDLE_DEV
		env(EnvUpdateBase, "https://drill.example", EnvDev, "0"), // DIDLE_DEV not 1
		env(EnvDev, "1"), // no base
	} {
		c := &Client{}
		if got, err := ApplyBase(c, e); got != "" || err != nil || c.BaseURL != "" || c.AllowHost != nil {
			t.Fatalf("override leaked: %q %v %+v", got, err, c)
		}
	}
}

func TestApplyBaseValidation(t *testing.T) {
	for _, bad := range []string{"http://drill.example", "ftp://x", "https://user:pw@" + "drill.example", "https://", "::"} {
		if _, err := ApplyBase(&Client{}, env(EnvUpdateBase, bad, EnvDev, "1")); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	c := &Client{}
	got, err := ApplyBase(c, env(EnvUpdateBase, "https://drill.example:8443/x/", EnvDev, "1"))
	if err != nil || got != "https://drill.example:8443/x" || c.AllowInsecure {
		t.Fatalf("%q %v %+v", got, err, c)
	}
	if !c.AllowHost("drill.example") || c.AllowHost("api.github.com") || c.AllowHost("evil.example") {
		t.Fatal("allow-list is not the exact override host")
	}
	c = &Client{}
	if _, err := ApplyBase(c, env(EnvUpdateBase, "http://127.0.0.1:9", EnvDev, "1")); err != nil || !c.AllowInsecure {
		t.Fatalf("loopback http refused: %v", err)
	}
}

// The override adds no trust: an unsigned, wrong-key or tampered manifest served from the override base is refused
// exactly as from GitHub, and the trusted key still verifies a good one. Run for two platforms' asset sets.
func TestOverrideBaseAddsNoTrust(t *testing.T) {
	for _, goos := range []string{"linux", "windows"} {
		t.Run(goos, func(t *testing.T) {
			f, _ := newFake(t) // installs the embedded test key; f.priv signs
			r := f.rel("didle-v0.2.0", "0.2.0", ChannelStable, []byte("x"))
			r.m.Assets[0].OS = goos
			if goos == "windows" {
				r.m.Assets[0].Name = "didle-0.2.0-windows-x86_64.zip"
			}
			c := &Client{}
			if _, err := ApplyBase(c, env(EnvUpdateBase, f.srv.URL, EnvDev, "1")); err != nil {
				t.Fatal(err)
			}
			rel, _, err := c.Check(context.Background(), "", "")
			if err != nil || rel.Manifest.Version != "0.2.0" {
				t.Fatalf("good manifest from override base: %v", err)
			}
			// tampered signature (signed over different bytes)
			r.badSig = true
			if _, _, err := c.Check(context.Background(), "", ""); err == nil {
				t.Fatal("accepted a tampered signature")
			}
			r.badSig = false
			// wrong key: the embedded key is not the one that signed
			other, _ := newKey(t)
			defer ReplaceKeys(other)()
			if _, _, err := c.Check(context.Background(), "", ""); err == nil {
				t.Fatal("accepted a manifest signed by an untrusted key")
			}
		})
	}
}

// An unsigned manifest (empty or missing .sig) from the override base is refused.
func TestOverrideBaseUnsignedRefused(t *testing.T) {
	pub, _ := newKey(t)
	defer ReplaceKeys(pub)()
	f, _ := newFake(t)
	f.rel("didle-v0.2.0", "0.2.0", ChannelStable, []byte("x"))
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".sig") {
			w.Write(nil) // no signature
			return
		}
		f.serve(w, r)
	}))
	defer srv.Close()
	f.srv = srv // asset URLs in the list point at this server
	c := &Client{}
	if _, err := ApplyBase(c, env(EnvUpdateBase, srv.URL, EnvDev, "1")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.Check(context.Background(), "", ""); err == nil {
		t.Fatal("accepted an unsigned manifest")
	}
}

func TestOverrideBaseBlocksGitHubRedirect(t *testing.T) {
	f, _ := newFake(t)
	f.rel("didle-v0.2.0", "0.2.0", ChannelStable, []byte("x"))
	f.redirect = "https://github.com/x"
	c := &Client{}
	if _, err := ApplyBase(c, env(EnvUpdateBase, f.srv.URL, EnvDev, "1")); err != nil {
		t.Fatal(err)
	}
	if err := c.permitted(mustURL(t, "https://api.github.com/repos")); err == nil {
		t.Fatal("GitHub host reachable while the override is in force")
	}
}

func mustURL(t *testing.T, s string) *url.URL {
	u, err := url.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return u
}
