package printer_test

import (
	"testing"

	"github.com/VKCOM/php-parser/internal/tester"
)

func TestPropertyHooksPHP84(t *testing.T) {
	tester.NewParserPrintTestSuite(t).UsePHP8().Run(`<?php
class Foo {
	public string $a {
		get => $this->a ;
		set ( string $value ) { $this->a = $value; }
	}
	public array $b { #[Bar] final &get {} }
	public string $d = 'x' { get => $this->d; }
	public function __construct(public string $e { get => $this->e; }, public int $f = 1 { set(int $v) { $this->f = $v; } }) {}
}
interface Baz {
	public int $c { get; set(); }
}
`)
}

func TestAsymmetricVisibilityPHP84(t *testing.T) {
	tester.NewParserPrintTestSuite(t).UsePHP8().Run(`<?php
class Foo {
	public private(set) int $a;
	protected(set) string $b;
	public function __construct(public PROTECTED(SET) int $c) {}
}
`)
}

func TestNewWithoutParenthesesPHP84(t *testing.T) {
	tester.NewParserPrintTestSuite(t).UsePHP8().Run(`<?php
new Foo ( ) -> bar();
new Foo()::BAR;
new Foo()['baz'];
new class {}->qux;
`)
}

func TestFunctionNamedExitPHP84(t *testing.T) {
	tester.NewParserPrintTestSuite(t).UsePHP8().Run(`<?php
function exit(string|int $status = 0): never {}
function die(): never {}
`)
}
