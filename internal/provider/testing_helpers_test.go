package provider

import (
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func regexpMust(pattern string) *regexp.Regexp {
	return regexp.MustCompile(pattern)
}

// importID builds "<a>/<b>" from two attributes of a resource in state.
func importID(name, first, second string) func(*terraform.State) (string, error) {
	return func(state *terraform.State) (string, error) {
		resource, ok := state.RootModule().Resources[name]
		if !ok {
			return "", fmt.Errorf("%s not in state", name)
		}

		return resource.Primary.Attributes[first] + "/" + resource.Primary.Attributes[second], nil
	}
}
