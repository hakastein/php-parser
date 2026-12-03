package printer_test

import (
	"testing"

	"github.com/VKCOM/php-parser/internal/tester"
)

func TestClassConstTypePHP83(t *testing.T) {
	tester.NewParserPrintTestSuite(t).UsePHP8().Run(`<?php
interface Foo {
	const int A = 1;
	public const string|null DEFAULT = null, B = 'b';
}
`)
}

func TestAnonymousClassReadonlyModifierPHP83(t *testing.T) {
	tester.NewParserPrintTestSuite(t).UsePHP8().Run(`<?php
new readonly class ( $a ) {};
`)
}

func TestDynamicClassConstFetchPHP83(t *testing.T) {
	tester.NewParserPrintTestSuite(t).UsePHP8().Run(`<?php
Foo::{$n};
static::{'X'};
Foo::{ $a . $b };
Foo::{$n}();
`)
}
