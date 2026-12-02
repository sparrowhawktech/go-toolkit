package util_test

import (
	"bytes"
	"log"
	"testing"

	"sparrowhawktech/toolkit/util"
)

func TestConfigLoggersOutputWritesTagsToTheOutputAndLeavesTheStandardLogger(t *testing.T) {
	standardOutput := log.Writer()
	output := &bytes.Buffer{}
	util.ConfigLoggersOutput(output, 0, "info")

	util.Log("info").Print("kept")
	util.Log("debug").Print("dropped")

	if written := output.String(); written != "info: kept\n" {
		panic("the output holds " + written)
	}
	if !util.Loggable("info") || util.Loggable("debug") {
		panic("Loggable does not follow the configured tags")
	}
	if log.Writer() != standardOutput {
		panic("ConfigLoggersOutput redirected the standard logger")
	}
}
