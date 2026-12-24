package tfgen_test

import (
	"bytes"
	"fmt"

	"github.com/ably/tfgen"
)

// Example builds a minimal stack using only the core API and writes it as
// Terraform JSON.
func Example() {
	stack := tfgen.NewStack("example")

	file := &tfgen.Resource{
		Type: "local_file",
		Name: "hello",
		Config: tfgen.Config{
			"content":  "hello, world",
			"filename": "hello.txt",
		},
	}
	stack.AddResource(file)

	// Reference an attribute of the resource in an output.
	stack.AddOutput(&tfgen.Output{
		Name:  "path",
		Value: file.Ref("filename"),
	})

	var buf bytes.Buffer
	if err := stack.Write(&buf); err != nil {
		panic(err)
	}

	fmt.Print(buf.String())
	// Output:
	// {
	//   "output": {
	//     "path": {
	//       "value": "${local_file.hello.filename}"
	//     }
	//   },
	//   "resource": {
	//     "local_file": {
	//       "hello": {
	//         "content": "hello, world",
	//         "filename": "hello.txt"
	//       }
	//     }
	//   }
	// }
}

// ExampleStack_AddRemoved drops a resource from state without destroying it.
func ExampleStack_AddRemoved() {
	stack := tfgen.NewStack("example")

	stack.AddRemoved(&tfgen.Removed{
		From:      "aws_s3_bucket.logs",
		Lifecycle: &tfgen.RemovedLifecycle{Destroy: false},
	})

	var buf bytes.Buffer
	if err := stack.Write(&buf); err != nil {
		panic(err)
	}

	fmt.Print(buf.String())
	// Output:
	// {
	//   "removed": [
	//     {
	//       "from": "aws_s3_bucket.logs",
	//       "lifecycle": {
	//         "destroy": false
	//       }
	//     }
	//   ]
	// }
}

// ExampleStack_AddMoved renames a resource without recreating it.
func ExampleStack_AddMoved() {
	stack := tfgen.NewStack("example")

	stack.AddMoved(&tfgen.Moved{
		From: "aws_s3_bucket.logs",
		To:   "aws_s3_bucket.access_logs",
	})

	var buf bytes.Buffer
	if err := stack.Write(&buf); err != nil {
		panic(err)
	}

	fmt.Print(buf.String())
	// Output:
	// {
	//   "moved": [
	//     {
	//       "from": "aws_s3_bucket.logs",
	//       "to": "aws_s3_bucket.access_logs"
	//     }
	//   ]
	// }
}

// ExampleStack_AddImport brings an existing bucket into state.
func ExampleStack_AddImport() {
	stack := tfgen.NewStack("example")

	stack.AddImport(&tfgen.Import{
		To: "aws_s3_bucket.logs",
		ID: "my-logs-bucket",
	})

	var buf bytes.Buffer
	if err := stack.Write(&buf); err != nil {
		panic(err)
	}

	fmt.Print(buf.String())
	// Output:
	// {
	//   "import": [
	//     {
	//       "id": "my-logs-bucket",
	//       "to": "aws_s3_bucket.logs"
	//     }
	//   ]
	// }
}
