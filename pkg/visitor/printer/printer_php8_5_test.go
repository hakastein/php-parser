package printer_test

import (
	"testing"

	"github.com/VKCOM/php-parser/internal/tester"
)

func TestFunctionNamedClonePHP85(t *testing.T) {
	tester.NewParserPrintTestSuite(t).UsePHP8().Run(`<?php
function clone(object $object): object {}
`)
}

func TestConstAttributesPHP85(t *testing.T) {
	tester.NewParserPrintTestSuite(t).UsePHP8().Run(`<?php
#[Deprecated]
const FOO = 1;
`)
}
