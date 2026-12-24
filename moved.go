package tfgen

// MovedBlocks is a collection of Moved configurations.
type MovedBlocks []*Moved

func (ms MovedBlocks) generate() []map[string]any {
	out := make([]map[string]any, len(ms))
	for i, m := range ms {
		out[i] = m.generate()
	}

	return out
}

// Moved represents a moved block in a Terraform configuration, which changes
// the address of a resource or module in state without recreating it.
type Moved struct {
	From string // previous address, e.g. "aws_s3_bucket.old"; not an interpolation
	To   string // new address, e.g. "aws_s3_bucket.new"; not an interpolation
}

func (m *Moved) generate() map[string]any {
	return map[string]any{
		"from": m.From,
		"to":   m.To,
	}
}
