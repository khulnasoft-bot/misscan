package sql

import (
	"testing"

	"github.com/stretchr/testify/assert"

	misscanTypes "github.com/khulnasoft-lab/misscan/pkg/types"
)

func TestDatabaseFamily(t *testing.T) {
	meta := misscanTypes.NewTestMetadata()

	cases := map[string]string{
		"MYSQL_8_0":                  "MYSQL",
		"MYSQL_5_7":                  "MYSQL",
		"POSTGRES_14":                "POSTGRES",
		"SQLSERVER_2017_STANDARD":    "SQLSERVER",
		"SQLSERVER_2019_EXPRESS":     "SQLSERVER",
		"POSTGRES_14_WITHOUT_FAMILY": "POSTGRES",
		"CUSTOM":                     "CUSTOM",
	}
	for version, want := range cases {
		i := &DatabaseInstance{DatabaseVersion: misscanTypes.String(version, meta)}
		assert.Equal(t, want, i.DatabaseFamily(), "version %q", version)
	}
}
