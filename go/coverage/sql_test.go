package coverage_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"sparrowhawktech/toolkit/coverage"
	"sparrowhawktech/toolkit/sql"
	"sparrowhawktech/toolkit/tx"
	"sparrowhawktech/toolkit/util"
)

const icuCreateOptions = "TEMPLATE template0 LOCALE_PROVIDER icu ICU_LOCALE 'en-US' LOCALE 'en_US.UTF-8'"

func TestSetupDb(t *testing.T) {
	folder, err := os.MkdirTemp("", "coverage-setupdb")
	util.CheckErr(err)
	defer func() { util.CheckErr(os.RemoveAll(folder)) }()
	writeScript(folder, "good.sql", "create table good(id bigint);")
	writeScript(folder, "broken.sql", "create table first(id bigint);\nselect * from missing;\ncreate table after_failure(id bigint);")

	testCreateOptions(folder)
	testStopOnError(folder)
	testErrorsToleratedByDefault(folder)
}

// testCreateOptions: the options follow create database, so the database gets the locale provider asked for.
func testCreateOptions(folder string) {
	config := newConfig(folder, []string{"good.sql"})
	config.CreateOptions = util.PStr(icuCreateOptions)
	coverage.SetupDb(config, "coverage-setupdb-options", func(trx *tx.Transaction) {
		provider := queryString(trx, "select datlocprovider::text from pg_database where datname = current_database()")
		if provider != "i" {
			panic(fmt.Sprintf("locale provider %q, expected ICU (i)", provider))
		}
	})
}

// testStopOnError: a failing statement fails SetupDb.
func testStopOnError(folder string) {
	config := newConfig(folder, []string{"broken.sql"})
	config.StopOnError = util.PBool(true)
	if !panics(func() { coverage.SetupDb(config, "coverage-setupdb-stop", func(trx *tx.Transaction) {}) }) {
		panic("SetupDb with StopOnError did not fail on a failing statement")
	}
}

// testErrorsToleratedByDefault: without StopOnError the script runs to its end, as before the option existed.
func testErrorsToleratedByDefault(folder string) {
	config := newConfig(folder, []string{"broken.sql"})
	coverage.SetupDb(config, "coverage-setupdb-tolerate", func(trx *tx.Transaction) {
		if queryString(trx, "select to_regclass('after_failure')::text") != "after_failure" {
			panic("the statements after the failure did not run")
		}
	})
}

func newConfig(folder string, initScripts []string) coverage.Config {
	return coverage.Config{
		DatasourceConfig: &sql.DatasourceConfig{
			DriverName: util.PStr("postgres"),
			Name:       util.PStr("postgres://postgres:postgres@localhost/%s?sslmode=disable"),
		},
		SqlFolder:   &folder,
		InitScripts: initScripts,
	}
}

func writeScript(folder string, name string, content string) {
	util.CheckErr(os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600))
}

func queryString(trx *tx.Transaction, query string) string {
	rows := trx.Query(query)
	defer func() { util.CheckErr(rows.Close()) }()
	var value *string
	if rows.Next() {
		util.CheckErr(rows.Scan(&value))
	}
	if value == nil {
		return ""
	}
	return *value
}

func panics(fn func()) (result bool) {
	defer func() {
		if recover() != nil {
			result = true
		}
	}()
	fn()
	return false
}
