package main

import "os/exec"

func show(url string) error { return exec.Command("/usr/bin/open", url).Run() }
