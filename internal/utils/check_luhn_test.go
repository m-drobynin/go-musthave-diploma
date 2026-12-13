package utils

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckLuhn(t *testing.T) {
	correct := []string{
		"79927398713",
		"4532015112830366",
		"5425233430109903",
		"378282246310005",
		"6011111111111117",
	}
	incorrect := []string{
		"79927398714",
		"4532015112830367",
		"5425233430109904",
		"378282246310006",
		"6011111111111118",
		"",
	}

	for _, n := range correct {
		require.True(t, CheckLuhn(n))
	}

	for _, n := range incorrect {
		require.False(t, CheckLuhn(n))
	}
}
