package migrate

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testSchema = "CREATE TABLE `user` (\n\t`id` INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT\n);\n"

func TestRun(t *testing.T) {
	ctx := context.Background()

	t.Run("SchemaFile", func(t *testing.T) {
		dir := t.TempDir()
		schemaFile := filepath.Join(dir, "schema.sql")
		require.NoError(t, os.WriteFile(schemaFile, []byte(testSchema), 0644))
		dsn := filepath.Join(dir, "test.db")

		require.NoError(t, Run(ctx, SchemaFile(schemaFile), SQLite(dsn)))
		assert.Empty(t, sqliteTables(t, dsn))

		require.NoError(t, Run(ctx, SchemaFile(schemaFile), SQLite(dsn), WithExecute()))
		assert.ElementsMatch(t, []string{"user", "schema_version"}, sqliteTables(t, dsn))

		require.NoError(t, Run(ctx, SchemaFile(schemaFile), SQLite(dsn), WithExecute()))
	})

	t.Run("SchemaBytes", func(t *testing.T) {
		dsn := filepath.Join(t.TempDir(), "test.db")

		require.NoError(t, Run(ctx, SchemaBytes([]byte(testSchema)), SQLite(dsn), WithExecute()))
		assert.ElementsMatch(t, []string{"user", "schema_version"}, sqliteTables(t, dsn))
	})

	t.Run("WithOutput", func(t *testing.T) {
		dsn := filepath.Join(t.TempDir(), "test.db")

		buf := new(bytes.Buffer)
		require.NoError(t, Run(ctx, SchemaBytes([]byte(testSchema)), SQLite(dsn), WithOutput(buf)))
		assert.Contains(t, buf.String(), "CREATE TABLE `user`")

		buf.Reset()
		require.NoError(t, Run(ctx, SchemaBytes([]byte(testSchema)), SQLite(dsn), WithExecute(), WithOutput(buf)))
		assert.Contains(t, buf.String(), "Execute: CREATE TABLE `user`")
	})
}

func sqliteTables(t *testing.T, dsn string) []string {
	t.Helper()

	db, err := sql.Open("sqlite", dsn)
	require.NoError(t, err)
	defer db.Close()
	rows, err := db.Query("SELECT `name` FROM `sqlite_master` WHERE `type` = 'table' AND `name` NOT LIKE 'sqlite_%'")
	require.NoError(t, err)
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		require.NoError(t, rows.Scan(&name))
		names = append(names, name)
	}
	require.NoError(t, rows.Err())
	return names
}
