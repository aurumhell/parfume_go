package dbmigrate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSplitStatementsRespectsQuotedSemicolonsAndComments(t *testing.T) {
	source := `-- comment with ; must not split
INSERT INTO example(value) VALUES ('first; value');
/* block ; comment */
UPDATE example SET value = 'it''s; okay' WHERE id = 1;
SELECT "quoted;identifier" FROM example;`
	got := splitStatements(source)
	if len(got) != 3 {
		t.Fatalf("splitStatements returned %d statements, want 3: %#v", len(got), got)
	}
	if got[0] == "" || got[1] == "" || got[2] == "" {
		t.Fatal("splitStatements returned an empty statement")
	}
}

func TestMigrationFilesCanBeSplitIntoStatements(t *testing.T) {
	directory := filepath.Join("..", "..", "db", "migrations")
	files, err := os.ReadDir(directory)
	if err != nil {
		t.Fatalf("read migration directory: %v", err)
	}
	count := 0
	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".sql" {
			continue
		}
		count++
		source, err := os.ReadFile(filepath.Join(directory, file.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", file.Name(), err)
		}
		statements := splitStatements(string(source))
		if len(statements) == 0 {
			t.Errorf("migration %s contains no SQL statements", file.Name())
		}
		for index, statement := range statements {
			if strings.TrimSpace(statement) == "" {
				t.Errorf("migration %s statement %d is empty", file.Name(), index+1)
			}
		}
	}
	if count == 0 {
		t.Fatal("no SQL migration files found")
	}
}
