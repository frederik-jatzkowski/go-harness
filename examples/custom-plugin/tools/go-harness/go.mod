module example.com/shop/tools/go-harness

go 1.27.1

tool example.com/shop/tools/go-harness

require github.com/frederik-jatzkowski/go-harness v0.0.0

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/rogpeppe/go-internal v1.16.0 // indirect
	github.com/spf13/cobra v1.10.2 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
	go.yaml.in/yaml/v3 v3.0.4 // indirect
	golang.org/x/mod v0.41.0 // indirect
	golang.org/x/sync v0.23.0 // indirect
	golang.org/x/tools v0.51.0 // indirect
)

// Only this example needs the replace directive, to use the surrounding checkout.
replace github.com/frederik-jatzkowski/go-harness => ../../../..
