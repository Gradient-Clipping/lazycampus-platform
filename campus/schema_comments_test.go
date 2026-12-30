package campus

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestApplicationSchemaComments(t *testing.T) {
	db := testDatabase(t)
	require.NoError(t, Migrate(db))
	require.NoError(t, db.Exec("UPDATE app_schema_comments SET document=JSON_OBJECT('obsolete',true) WHERE id=1").Error)
	require.NoError(t, Migrate(db))
	var published string
	require.NoError(t, db.Raw("SELECT document FROM app_schema_comments WHERE id=1").Scan(&published).Error)
	require.JSONEq(t, schemaComments, published)
	var schema struct {
		Tables  map[string]string
		Columns map[string]string
		Shared  map[string]string `json:"shared_columns"`
	}
	require.NoError(t, json.Unmarshal([]byte(published), &schema))
	var fields []struct{ TableName, ColumnName string }
	require.NoError(t, db.Raw("SELECT TABLE_NAME AS table_name, COLUMN_NAME AS column_name FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name LIKE 'platform%'").Scan(&fields).Error)
	require.NotEmpty(t, fields)
	for _, f := range fields {
		require.NotEmpty(t, schema.Tables[f.TableName])
		key := f.TableName + "." + f.ColumnName
		require.True(t, schema.Columns[key] != "" || schema.Shared[f.ColumnName] != "", key)
	}
}
