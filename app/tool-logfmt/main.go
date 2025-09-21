package main

import "back-core-banjay/pkg/mlog"

func main() {
	l := mlog.New()
	l.Info("logfmt tool ready", "env", "dev")
}
