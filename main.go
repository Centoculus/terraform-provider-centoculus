package main

import (
	"context"
	"flag"
	"log"

	"github.com/centoculus/terraform-provider-centoculus/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

// Set by goreleaser.
var (
	version = "dev"
	commit  = ""
)

//go:generate go tool tfplugindocs generate --provider-name centoculus

func main() {
	_ = commit

	var debug bool
	flag.BoolVar(&debug, "debug", false, "run the provider with support for debuggers like delve")
	flag.Parse()

	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/centoculus/centoculus",
		Debug:   debug,
	})
	if err != nil {
		log.Fatal(err.Error())
	}
}
