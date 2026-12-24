package tfgen

// TerraformConfig holds the building blocks of a single Terraform
// configuration: the terraform block, providers, resources, data sources,
// modules, variables, outputs, and moved, removed, and import blocks.
type TerraformConfig struct {
	Data           DataSources     // data source blocks
	Imports        Imports         // import blocks
	Modules        Modules         // module blocks
	Moved          MovedBlocks     // moved blocks
	Outputs        Outputs         // output blocks
	Providers      Providers       // provider blocks
	Removed        RemovedBlocks   // removed blocks
	Resources      Resources       // resource blocks
	TerraformBlock *TerraformBlock // the terraform block, if any
	Variables      Variables       // variable blocks
}
