package php8_test

import (
	"testing"

	"github.com/VKCOM/php-parser/internal/tester"
	"github.com/VKCOM/php-parser/pkg/token"
)

func TestAsymmetricVisibilityTokens(t *testing.T) {
	suite := tester.NewLexerTokenStructTestSuite(t)
	suite.UsePHP8()
	suite.Code = "<?php public(set) Protected(Set) private(set) private (set)"
	suite.Expected = []*token.Token{
		{
			ID:    token.T_PUBLIC_SET,
			Value: []byte("public(set)"),
		},
		{
			ID:    token.T_PROTECTED_SET,
			Value: []byte("Protected(Set)"),
		},
		{
			ID:    token.T_PRIVATE_SET,
			Value: []byte("private(set)"),
		},
		{
			ID:    token.T_PRIVATE,
			Value: []byte("private"),
		},
		{
			ID:    '(',
			Value: []byte("("),
		},
		{
			ID:    token.T_STRING,
			Value: []byte("set"),
		},
		{
			ID:    ')',
			Value: []byte(")"),
		},
	}
	suite.Run()
}
