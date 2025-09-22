package utils

import (
	"github.com/davecgh/go-spew/spew"
	"os"
)

func Dd(v ...interface{}) {
	spew.Dump(v...)
	os.Exit(1)
}

func Dump(v ...interface{}) {
	spew.Dump(v...)
}