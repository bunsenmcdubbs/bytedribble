package bencoding

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var testCases = []struct {
	name  string
	value any
	bytes []byte
}{
	{
		name:  "empty string",
		value: "",
		bytes: []byte("0:"),
	},
	{
		name:  "simple string",
		value: "hello",
		bytes: []byte("5:hello"),
	},
	{
		name:  "longer string",
		value: "hello, world! 123 i1el :::",
		bytes: []byte("26:hello, world! 123 i1el :::"),
	},
	{
		name:  "positive number",
		value: 13084891,
		bytes: []byte("i13084891e"),
	},
	{
		name:  "negative number",
		value: -31,
		bytes: []byte("i-31e"),
	},
	{
		name:  "zero",
		value: 0,
		bytes: []byte("i0e"),
	},
	{
		name:  "[]int",
		value: []any{10, -34, 0, 3},
		bytes: []byte("li10ei-34ei0ei3ee"),
	},
	{
		name:  "[]string",
		value: []any{"hello", "world", "beee:epboooop"},
		bytes: []byte("l5:hello5:world13:beee:epboooope"),
	},
	{
		name: "map[string]int",
		value: map[string]any{
			"hello": 123,
			"abc":   -444,
		},
		bytes: []byte("d3:abci-444e5:helloi123ee"),
	},
	{
		name: "map[string]string",
		value: map[string]any{
			"hello": "world",
			"abc":   "alphabet",
		},
		bytes: []byte("d3:abc8:alphabet5:hello5:worlde"),
	},
	{
		name: "[]map[string]mixed",
		value: []any{
			map[string]any{
				"another": 123,
				"test":    "value",
			},
			map[string]any{
				"different": "map",
			},
		},
		bytes: []byte("ld7:anotheri123e4:test5:valueed9:different3:mapee"),
	},
}

func TestMarshal(t *testing.T) {
	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.bytes, Marshal(tt.value))
		})
	}
}
