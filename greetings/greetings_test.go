package greetings

import (
	"testing"
	"regexp"
)

// TestHelloName calls greetings.Hello with a name
// checks for a valid ret val
func TestHelloName(t *testing.T) {
	name := "Gladys"
	want := regexp.MustCompile(`\b`+ name + `\b`)
	msg, err := Hello(name)
	if !want.MatchString(msg) || err != nil {
		t.Errorf(`Hello(%q) = %q, %v, want match for %#q, nil`, name, msg, err, want)
	}
}
 
//TestHelloEmpty calls greetings.Hello with an empty string
// checks for an error
func TestHelloEmpty(t *testing.T) {
	msg, err := Hello("")
	if msg != "" || err == nil {
		t.Errorf(`Hello("") = %q, %v, want"", error`, msg, err)
	}
}