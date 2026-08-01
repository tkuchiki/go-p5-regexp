package p5regexp_test

import (
	"fmt"
	"log"

	p5regexp "github.com/tkuchiki/go-p5-regexp"
)

// This example uses lookbehind and a backreference, two Perl regular
// expression features that are not supported by Go's standard regexp package.
func Example() {
	re, err := p5regexp.Compile(`(?<=user-)([a-z]+)-\1`)
	if err != nil {
		log.Fatal(err)
	}
	defer re.Close()

	matches, err := re.FindAllString("user-go-go user-perl-perl", -1)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(matches)
	// Output:
	// [go-go perl-perl]
}

// An Engine provides an explicit lifecycle scope for compiled patterns.
func ExampleEngine() {
	engine, err := p5regexp.NewEngine()
	if err != nil {
		log.Fatal(err)
	}
	defer engine.Close()

	re, err := engine.Compile(`(?<=USD )\d+`)
	if err != nil {
		log.Fatal(err)
	}
	defer re.Close()

	price, err := re.FindString("Price: USD 125")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(price)
	// Output:
	// 125
}
