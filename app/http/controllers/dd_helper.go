package controllers

import appdebug "goravel/app/support/debug"

func dd(values ...any) {
	appdebug.DDWithSkip(1, values...)
}
