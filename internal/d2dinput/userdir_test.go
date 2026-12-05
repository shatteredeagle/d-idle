package d2dinput

import (
	"reflect"
	"testing"
)

func TestUserDirEnv(t *testing.T) {
	want := []string{"D2D_USER_DIR=/h/config/d2d"}
	if got := UserDirEnv("darwin", "/h/config", nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("darwin: %v", got)
	}
	for _, os := range []string{"linux", "windows"} {
		if got := UserDirEnv(os, "/h", nil); got != nil {
			t.Fatalf("%s must be unchanged, got %v", os, got)
		}
	}
	if got := UserDirEnv("darwin", "", nil); got != nil {
		t.Fatalf("no home: %v", got)
	}
}

// The caller's value (the bundle's data dir) wins on every GOOS.
func TestUserDirEnvCallerWins(t *testing.T) {
	env := []string{"PATH=/bin", "D2D_USER_DIR=/bundle/data"}
	for _, goos := range []string{"darwin", "linux", "windows", "freebsd", ""} {
		if got := UserDirEnv(goos, "/h/config", env); got != nil {
			t.Errorf("%s: caller value must win, got %v", goos, got)
		}
	}
}
