// Command go-harness checks a Go module with the curated plugins.
package main

import (
	"github.com/frederik-jatzkowski/go-harness/pkg/harness"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugins"
)

func main() { harness.Main(plugins.Default()...) }
