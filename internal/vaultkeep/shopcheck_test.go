package vaultkeep

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckShop(t *testing.T) {
	dir := t.TempDir()
	if f := CheckShop(dir); len(f) != 0 {
		t.Fatalf("no journal is clean: %+v", f)
	}
	j := `{"v":1,"orders":[{"key":"a","payId":"vs-a","buy":"tab","tab":"t5","state":"done","price":1500},` +
		`{"key":"b","payId":"vs-b","buy":"cap","tab":"gems","tier":2,"state":"paid","price":20000},` +
		`{"key":"c","payId":"vs-c","buy":"currency","tab":"runes","state":"queued","price":15000}]}`
	if err := os.WriteFile(filepath.Join(dir, ShopFile), []byte(j), 0o600); err != nil {
		t.Fatal(err)
	}
	f := CheckShop(dir)
	if len(f) != 2 || f[0].ID != "vs-b" || f[1].ID != "vs-c" || f[0].Kind != FindOrphanShop || !strings.Contains(f[0].Text, "cap tier 2 on gems") {
		t.Fatalf("findings %+v", f)
	}
	os.WriteFile(filepath.Join(dir, ShopFile), []byte("{"), 0o600)
	if f := CheckShop(dir); len(f) != 1 || !strings.Contains(f[0].Text, "unreadable") {
		t.Fatalf("torn journal: %+v", f)
	}
}
