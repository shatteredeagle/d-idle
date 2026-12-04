package d2dinput

import (
	"reflect"
	"testing"
)

func TestUserDirEnv(t *testing.T) {
	want := []string{"D2D_USER_DIR=/h/config/d2d"}
	if got := userDirEnv("darwin", "/h/config"); !reflect.DeepEqual(got, want) {
		t.Fatalf("darwin: %v", got)
	}
	for _, os := range []string{"linux", "windows"} {
		if got := userDirEnv(os, "/h"); got != nil {
			t.Fatalf("%s must be unchanged, got %v", os, got)
		}
	}
	if got := userDirEnv("darwin", ""); got != nil {
		t.Fatalf("no home: %v", got)
	}
}
