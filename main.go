package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"authzero.dev/terraform-provider-authzero/internal/provider"
)

const address = "registry.terraform.io/authzerodotdev/authzero"

var version = "dev"

func main() {
	debug := flag.Bool("debug", false, "run the provider for a debugger")
	flag.Parse()
	err := providerserver.Serve(context.Background(), provider.New(version, provider.Options{}), providerserver.ServeOpts{
		Address: address, Debug: *debug, ProtocolVersion: 6,
	})
	if err != nil {
		log.Fatal(err) //nolint:forbidigo // Terraform reads the standard error of its plugins
	}
}
