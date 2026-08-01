package main

import (
	"log"

	p5regexp "github.com/tkuchiki/go-p5-regexp"
)

func main() {
	re, err := p5regexp.Compile(`(?<=user-)([a-z]+)-\1`)
	if err != nil {
		log.Fatal(err)
	}
	defer re.Close()

	if _, err := re.MatchString("user-perl-perl"); err != nil {
		log.Fatal(err)
	}
}
