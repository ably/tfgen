package tfgen

// Imports is a collection of Import configurations.
type Imports []*Import

func (is Imports) generate() []map[string]any {
	out := make([]map[string]any, len(is))
	for i, im := range is {
		out[i] = im.generate()
	}

	return out
}

// Import represents an import block in a Terraform configuration, which brings
// an existing object into state.
type Import struct {
	To       string // address to import to, e.g. "aws_s3_bucket.example"; not an interpolation
	ID       string // provider-specific ID of the existing object
	Provider string // optional provider configuration, e.g. "aws.us_east_1"; omitted when empty
	ForEach  any    // optional collection to import from; To and ID can then use each.key and each.value
}

func (i *Import) generate() map[string]any {
	out := map[string]any{
		"to": i.To,
		"id": i.ID,
	}

	if i.Provider != "" {
		out["provider"] = i.Provider
	}

	if i.ForEach != nil {
		out["for_each"] = i.ForEach
	}

	return out
}
