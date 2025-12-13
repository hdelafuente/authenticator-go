package shared

import (
	"log"
	"os"
	"runtime/debug"
)

var DEBUG = os.Getenv("DEBUG") == "1"

func LogError(msg string, err error) {
	if DEBUG {
		log.Printf("%s: %+v\n%s", msg, err, debug.Stack())
	} else {
		log.Printf("%s: %+v", msg, err)
	}
}
