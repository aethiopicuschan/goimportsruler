package lang_test

import (
	"testing"

	"github.com/aethiopicuschan/goimportsruler/pkg/lang"
	"github.com/stretchr/testify/assert"
)

func TestNormalizePathArg(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   string
		want string
	}{
		{in: "./...", want: "."},
		{in: "...", want: "."},
		{in: "pkg/...", want: "pkg"},
		{in: "./pkg/sub/...", want: "./pkg/sub"},
		{in: ".", want: "."},
		{in: "./pkg", want: "./pkg"},
		{in: "cmd/root.go", want: "cmd/root.go"},
		{in: "../other/...", want: "../other"},
		{in: "..", want: ".."},
	}

	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, lang.NormalizePathArg(tc.in))
		})
	}
}
