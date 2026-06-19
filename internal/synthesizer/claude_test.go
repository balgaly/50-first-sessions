package synthesizer

import (
	"testing"
)

func TestStripFences(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "no fence",
			input: `{"project_identity":"test"}`,
			want:  `{"project_identity":"test"}`,
		},
		{
			name:  "plain fence",
			input: "```\n{\"project_identity\":\"test\"}\n```",
			want:  `{"project_identity":"test"}`,
		},
		{
			name:  "json language tag",
			input: "```json\n{\"project_identity\":\"test\"}\n```",
			want:  `{"project_identity":"test"}`,
		},
		{
			name:  "leading and trailing whitespace",
			input: "   ```json\n{\"project_identity\":\"test\"}\n```   ",
			want:  `{"project_identity":"test"}`,
		},
		{
			name:  "prose text no fence",
			input: "I cannot help with that request.",
			want:  "I cannot help with that request.",
		},
		{
			name:  "multiline json in fence",
			input: "```json\n{\n  \"project_identity\": \"test\",\n  \"next_scene\": \"do x\"\n}\n```",
			want:  "{\n  \"project_identity\": \"test\",\n  \"next_scene\": \"do x\"\n}",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := stripFences(tc.input)
			if got != tc.want {
				t.Errorf("stripFences(%q)\n  got:  %q\n  want: %q", tc.input, got, tc.want)
			}
		})
	}
}
