// Command go-harness checks the shop with the curated plugins and its own.
package main

import (
	"example.com/shop/tools/go-harness/imports"
	"github.com/frederik-jatzkowski/go-harness/pkg/harness"
	"github.com/frederik-jatzkowski/go-harness/pkg/plugins"
)

func main() {
	harness.Main(append(plugins.Default(), imports.New())...)
}
