package db

import (
	"io/fs"
	"testing"

	"cbt-go/migrations"
)

func TestSplitStatements(t *testing.T) {
	got := SplitStatements("-- +statement\nCREATE A;\n-- +statement\n\n-- +statement\nCREATE B;")
	if len(got) != 2 || got[0] != "CREATE A;" || got[1] != "CREATE B;" {
		t.Fatalf("dapat %q", got)
	}
}

func TestMigrasiTerEmbed(t *testing.T) {
	names, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil || len(names) == 0 {
		t.Fatalf("migrasi tidak ter-embed: %v %v", names, err)
	}
}
