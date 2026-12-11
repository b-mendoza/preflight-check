// Package main checks application code with the backend analyzers.
package main

import (
	"golang.org/x/tools/go/analysis/multichecker"

	"preflight-check/lint/httpclienttimeout"
	"preflight-check/lint/httpservertimeout"
	"preflight-check/lint/nodeferfunclit"
	"preflight-check/lint/noemptyinterface"
	"preflight-check/lint/noerrortextresponse"
	"preflight-check/lint/nohiddentestsignal"
	"preflight-check/lint/nolocalfunclit"
	"preflight-check/lint/nonillogger"
	"preflight-check/lint/nopanicvalue"
	"preflight-check/lint/nopartialrecordassert"
	"preflight-check/lint/noresponsewriterwrapper"
	"preflight-check/lint/notestpackagevar"
	"preflight-check/lint/nourltext"
)

func main() {
	multichecker.Main(
		httpclienttimeout.Analyzer,
		httpservertimeout.Analyzer,
		nodeferfunclit.Analyzer,
		noemptyinterface.Analyzer,
		noerrortextresponse.Analyzer,
		nohiddentestsignal.Analyzer,
		nolocalfunclit.Analyzer,
		nonillogger.Analyzer,
		nopanicvalue.Analyzer,
		nopartialrecordassert.Analyzer,
		noresponsewriterwrapper.Analyzer,
		notestpackagevar.Analyzer,
		nourltext.Analyzer,
	)
}
