package tfgen

// RemovedBlocks is a collection of Removed configurations.
type RemovedBlocks []*Removed

func (rs RemovedBlocks) generate() []map[string]any {
	out := make([]map[string]any, len(rs))
	for i, r := range rs {
		out[i] = r.generate()
	}

	return out
}

// Removed represents a removed block in a Terraform configuration, which drops
// a resource or module from state. Terraform also destroys the remote object by
// default. Set Lifecycle to &RemovedLifecycle{Destroy: false} to keep it.
type Removed struct {
	From      string            // address to remove, e.g. "aws_s3_bucket.example"; not an interpolation
	Lifecycle *RemovedLifecycle // optional; when nil, Terraform destroys the object and OpenTofu keeps it
}

// RemovedLifecycle represents the lifecycle block of a removed block.
// OpenTofu 1.9 rejects it, and Terraform needs it to keep the object.
type RemovedLifecycle struct {
	Destroy bool // whether to destroy the object as well as removing it from state
}

func (r *Removed) generate() map[string]any {
	out := map[string]any{
		"from": r.From,
	}

	if r.Lifecycle != nil {
		out["lifecycle"] = map[string]any{
			"destroy": r.Lifecycle.Destroy,
		}
	}

	return out
}
