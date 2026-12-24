package tfgen

import (
	"testing"
)

func TestStackStateBlocksJSON(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*Stack)
		want  string
	}{
		{
			name:  "omits keys when there are no blocks",
			setup: func(*Stack) {},
			want:  "{}\n",
		},
		{
			name: "removed with and without lifecycle",
			setup: func(s *Stack) {
				s.AddRemoved(&Removed{From: "terraform_data.a"})
				s.AddRemoved(&Removed{From: "module.b", Lifecycle: &RemovedLifecycle{}})
				s.AddRemoved(&Removed{From: "terraform_data.c", Lifecycle: &RemovedLifecycle{Destroy: true}})
			},
			want: `{
  "removed": [
    {
      "from": "terraform_data.a"
    },
    {
      "from": "module.b",
      "lifecycle": {
        "destroy": false
      }
    },
    {
      "from": "terraform_data.c",
      "lifecycle": {
        "destroy": true
      }
    }
  ]
}
`,
		},
		{
			name: "moved",
			setup: func(s *Stack) {
				s.AddMoved(&Moved{From: "terraform_data.old", To: "terraform_data.new"})
			},
			want: `{
  "moved": [
    {
      "from": "terraform_data.old",
      "to": "terraform_data.new"
    }
  ]
}
`,
		},
		{
			name: "import with and without optional arguments",
			setup: func(s *Stack) {
				s.AddImport(&Import{To: "aws_s3_bucket.a", ID: "bucket-a"})
				s.AddImport(&Import{
					To:       "aws_s3_bucket.b[each.key]",
					ID:       "${each.value}",
					Provider: "aws.us_east_1",
					ForEach:  map[string]string{"x": "bucket-x"},
				})
			},
			want: `{
  "import": [
    {
      "id": "bucket-a",
      "to": "aws_s3_bucket.a"
    },
    {
      "for_each": {
        "x": "bucket-x"
      },
      "id": "${each.value}",
      "provider": "aws.us_east_1",
      "to": "aws_s3_bucket.b[each.key]"
    }
  ]
}
`,
		},
		{
			name: "setters replace existing blocks",
			setup: func(s *Stack) {
				s.AddRemoved(&Removed{From: "terraform_data.a"})
				s.AddMoved(&Moved{From: "terraform_data.a", To: "terraform_data.b"})
				s.AddImport(&Import{To: "terraform_data.a", ID: "a"})
				s.SetRemoved([]*Removed{{From: "terraform_data.z"}})
				s.SetMoved(nil)
				s.SetImports(nil)
			},
			want: `{
  "removed": [
    {
      "from": "terraform_data.z"
    }
  ]
}
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stack := NewStack("test")
			tt.setup(stack)

			got, err := stack.JSON()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if string(got) != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}
