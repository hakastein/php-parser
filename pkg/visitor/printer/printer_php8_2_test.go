package printer_test

import (
	"testing"

	"github.com/VKCOM/php-parser/internal/tester"
)

func TestDNFTypesPHP82(t *testing.T) {
	tester.NewParserPrintTestSuite(t).UsePHP8().Run(`<?php
class Foo {
	public const (A&B)|null C = null;
	public (A&B)|null $prop;

	public function __construct(
		public ( A & B ) | null $promoted,
	) {}

	public function f((A&B)|(C&D)|E $x): (static&A)|null {}
}
`)
}
