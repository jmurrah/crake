package connections

import (
	"fmt"
	"regexp"

	"go.yaml.in/yaml/v3"
)

var (
	connectionName = regexp.MustCompile("^[a-z][a-z0-9_-]{0,63}$")
	identifier     = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$")
)

func validateNode(node *yaml.Node) error {
	allowedTag := false
	switch node.Tag {
	case "", "!!map", "!!seq", "!!str", "!!int", "!!bool", "!!null", "!!float":
		allowedTag = true
	}
	if node.Kind == yaml.AliasNode || node.Anchor != "" || !allowedTag {
		return fmt.Errorf("%s does not allow aliases, anchors, or custom tags", manifestFile)
	}
	for _, child := range node.Content {
		if err := validateNode(child); err != nil {
			return err
		}
	}
	return nil
}
