package pkgspec

import yamlv3 "gopkg.in/yaml.v3"

// Credentials are decoded from their YAML nodes before map serialization can
// alphabetize properties. x-sf-order is the same UI annotation as capabilities.
func (p *Package) restoreCredentialOrder() error {
	var root yamlv3.Node
	if err := yamlv3.Unmarshal(p.Files["connector.yaml"], &root); err != nil {
		return err
	}
	annotateCredentialSchema(mappingChild(root.Content[0], "credentials"), p.Connector.Credentials)
	return nil
}

func annotateCredentialSchema(node *yamlv3.Node, schema map[string]any) {
	if node == nil || schema == nil {
		return
	}
	for node.Kind == yamlv3.AliasNode {
		node = node.Alias
	}
	if properties := mappingChild(node, "properties"); properties != nil {
		annotateCredentialProperties(properties, schema)
	}
	for _, key := range []string{"items", "additionalProperties", "not", "if", "then", "else"} {
		child, _ := schema[key].(map[string]any)
		annotateCredentialSchema(mappingChild(node, key), child)
	}
}

func annotateCredentialProperties(node *yamlv3.Node, schema map[string]any) {
	for node.Kind == yamlv3.AliasNode {
		node = node.Alias
	}
	fields, _ := schema["properties"].(map[string]any)
	order := []string{}
	for i := 0; i+1 < len(node.Content); i += 2 {
		name := node.Content[i].Value
		if name == "<<" {
			continue
		}
		order = append(order, name)
		child, _ := fields[name].(map[string]any)
		annotateCredentialSchema(node.Content[i+1], child)
	}
	if _, explicit := schema["x-sf-order"]; !explicit {
		schema["x-sf-order"] = order
	}
}
