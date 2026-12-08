package php8_test

import (
	"testing"

	"github.com/VKCOM/php-parser/internal/tester"
	"github.com/VKCOM/php-parser/pkg/ast"
	"github.com/VKCOM/php-parser/pkg/conf"
	"github.com/VKCOM/php-parser/pkg/errors"
	"github.com/VKCOM/php-parser/pkg/parser"
	"github.com/VKCOM/php-parser/pkg/position"
	"github.com/VKCOM/php-parser/pkg/version"
	"gotest.tools/assert"
)

func TestReadonlyModifier(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
class Foo {
	readonly string $a;
	private readonly string $a;
	private string $a;
	private readonly $a = 100;

	public function __construct(
		readonly string $a,
		private readonly string $a,
		private string $a,
		private readonly $a = 100,
	) {}
}
`

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtClass{
			Name: &ast.Identifier{
				Val: []byte("Foo"),
			},
			Stmts: []ast.Vertex{
				&ast.StmtPropertyList{
					Modifiers: []ast.Vertex{
						&ast.Identifier{
							Val: []byte("readonly"),
						},
					},
					Type: &ast.Name{
						Parts: []ast.Vertex{
							&ast.NamePart{
								Val: []byte("string"),
							},
						},
					},
					Props: []ast.Vertex{
						&ast.StmtProperty{
							Var: &ast.ExprVariable{
								Name: &ast.Identifier{
									Val: []byte("$a"),
								},
							},
						},
					},
				},
				&ast.StmtPropertyList{
					Modifiers: []ast.Vertex{
						&ast.Identifier{
							Val: []byte("private"),
						},
						&ast.Identifier{
							Val: []byte("readonly"),
						},
					},
					Type: &ast.Name{
						Parts: []ast.Vertex{
							&ast.NamePart{
								Val: []byte("string"),
							},
						},
					},
					Props: []ast.Vertex{
						&ast.StmtProperty{
							Var: &ast.ExprVariable{
								Name: &ast.Identifier{
									Val: []byte("$a"),
								},
							},
						},
					},
				},
				&ast.StmtPropertyList{
					Modifiers: []ast.Vertex{
						&ast.Identifier{
							Val: []byte("private"),
						},
					},
					Type: &ast.Name{
						Parts: []ast.Vertex{
							&ast.NamePart{
								Val: []byte("string"),
							},
						},
					},
					Props: []ast.Vertex{
						&ast.StmtProperty{
							Var: &ast.ExprVariable{
								Name: &ast.Identifier{
									Val: []byte("$a"),
								},
							},
						},
					},
				},
				&ast.StmtPropertyList{
					Modifiers: []ast.Vertex{
						&ast.Identifier{
							Val: []byte("private"),
						},
						&ast.Identifier{
							Val: []byte("readonly"),
						},
					},
					Props: []ast.Vertex{
						&ast.StmtProperty{
							Var: &ast.ExprVariable{
								Name: &ast.Identifier{
									Val: []byte("$a"),
								},
							},
							Expr: &ast.ScalarLnumber{
								Val: []byte("100"),
							},
						},
					},
				},
				&ast.StmtClassMethod{
					Modifiers: []ast.Vertex{
						&ast.Identifier{
							Val: []byte("public"),
						},
					},
					Name: &ast.Identifier{
						Val: []byte("__construct"),
					},
					Params: []ast.Vertex{
						&ast.Parameter{
							Modifiers: []ast.Vertex{
								&ast.Identifier{
									Val: []byte("readonly"),
								},
							},
							Type: &ast.Name{
								Parts: []ast.Vertex{
									&ast.NamePart{
										Val: []byte("string"),
									},
								},
							},
							Var: &ast.ExprVariable{
								Name: &ast.Identifier{
									Val: []byte("$a"),
								},
							},
						},
						&ast.Parameter{
							Modifiers: []ast.Vertex{
								&ast.Identifier{
									Val: []byte("private"),
								},
								&ast.Identifier{
									Val: []byte("readonly"),
								},
							},
							Type: &ast.Name{
								Parts: []ast.Vertex{
									&ast.NamePart{
										Val: []byte("string"),
									},
								},
							},
							Var: &ast.ExprVariable{
								Name: &ast.Identifier{
									Val: []byte("$a"),
								},
							},
						},
						&ast.Parameter{
							Modifiers: []ast.Vertex{
								&ast.Identifier{
									Val: []byte("private"),
								},
							},
							Type: &ast.Name{
								Parts: []ast.Vertex{
									&ast.NamePart{
										Val: []byte("string"),
									},
								},
							},
							Var: &ast.ExprVariable{
								Name: &ast.Identifier{
									Val: []byte("$a"),
								},
							},
						},
						&ast.Parameter{
							Modifiers: []ast.Vertex{
								&ast.Identifier{
									Val: []byte("private"),
								},
								&ast.Identifier{
									Val: []byte("readonly"),
								},
							},
							Var: &ast.ExprVariable{
								Name: &ast.Identifier{
									Val: []byte("$a"),
								},
							},
							DefaultValue: &ast.ScalarLnumber{
								Val: []byte("100"),
							},
						},
					},
					Stmt: &ast.StmtStmtList{
						Stmts: []ast.Vertex{},
					},
				},
			},
		},
	},
},`

	suite.Run()
}

func TestNeverType(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
function f(): never {}
`

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtFunction{
			Name: &ast.Identifier{
				Val: []byte("f"),
			},
			ReturnType: &ast.Name{
				Parts: []ast.Vertex{
					&ast.NamePart{
						Val: []byte("never"),
					},
				},
			},
			Stmts: []ast.Vertex{},
		},
	},
},`

	suite.Run()
}

func TestEnum(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
enum A {}
enum B implements Bar, Baz {
}
enum C: int implements Bar {}
`

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtEnum{
			Name: &ast.Identifier{
				Val: []byte("A"),
			},
			Stmts: []ast.Vertex{},
		},
		&ast.StmtEnum{
			Name: &ast.Identifier{
				Val: []byte("B"),
			},
			Implements: []ast.Vertex{
				&ast.Name{
					Parts: []ast.Vertex{
						&ast.NamePart{
							Val: []byte("Bar"),
						},
					},
				},
				&ast.Name{
					Parts: []ast.Vertex{
						&ast.NamePart{
							Val: []byte("Baz"),
						},
					},
				},
			},
			Stmts: []ast.Vertex{},
		},
		&ast.StmtEnum{
			Name: &ast.Identifier{
				Val: []byte("C"),
			},
			Type: &ast.Name{
				Parts: []ast.Vertex{
					&ast.NamePart{
						Val: []byte("int"),
					},
				},
			},
			Implements: []ast.Vertex{
				&ast.Name{
					Parts: []ast.Vertex{
						&ast.NamePart{
							Val: []byte("Bar"),
						},
					},
				},
			},
			Stmts: []ast.Vertex{},
		},
	},
},`

	suite.Run()
}

func TestIntersectionTypes(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
class Test {
    public A&B $prop;
}

function test(A&B $a): A&B {}
`

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtClass{
			Name: &ast.Identifier{
				Val: []byte("Test"),
			},
			Stmts: []ast.Vertex{
				&ast.StmtPropertyList{
					Modifiers: []ast.Vertex{
						&ast.Identifier{
							Val: []byte("public"),
						},
					},
					Type: &ast.Intersection{
						Types: []ast.Vertex{
							&ast.Name{
								Parts: []ast.Vertex{
									&ast.NamePart{
										Val: []byte("A"),
									},
								},
							},
							&ast.Name{
								Parts: []ast.Vertex{
									&ast.NamePart{
										Val: []byte("B"),
									},
								},
							},
						},
					},
					Props: []ast.Vertex{
						&ast.StmtProperty{
							Var: &ast.ExprVariable{
								Name: &ast.Identifier{
									Val: []byte("$prop"),
								},
							},
						},
					},
				},
			},
		},
		&ast.StmtFunction{
			Name: &ast.Identifier{
				Val: []byte("test"),
			},
			Params: []ast.Vertex{
				&ast.Parameter{
					Type: &ast.Intersection{
						Types: []ast.Vertex{
							&ast.Name{
								Parts: []ast.Vertex{
									&ast.NamePart{
										Val: []byte("A"),
									},
								},
							},
							&ast.Name{
								Parts: []ast.Vertex{
									&ast.NamePart{
										Val: []byte("B"),
									},
								},
							},
						},
					},
					Var: &ast.ExprVariable{
						Name: &ast.Identifier{
							Val: []byte("$a"),
						},
					},
				},
			},
			ReturnType: &ast.Intersection{
				Types: []ast.Vertex{
					&ast.Name{
						Parts: []ast.Vertex{
							&ast.NamePart{
								Val: []byte("A"),
							},
						},
					},
					&ast.Name{
						Parts: []ast.Vertex{
							&ast.NamePart{
								Val: []byte("B"),
							},
						},
					},
				},
			},
			Stmts: []ast.Vertex{},
		},
	},
},`

	suite.Run()
}

func TestEnumAsName(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
abstract class Enum extends Foo implements Bar {}
final class Foo extends ENUM {}
function f(enum $e): Enum { return new Enum; }
$a instanceof Enum;
echo Enum::class, Enum::FOO;
enum Suit: string { case H = 'h'; }
`

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtClass{
			Modifiers: []ast.Vertex{
				&ast.Identifier{
					Val: []byte("abstract"),
				},
			},
			Name: &ast.Identifier{
				Val: []byte("Enum"),
			},
			Extends: &ast.Name{
				Parts: []ast.Vertex{
					&ast.NamePart{
						Val: []byte("Foo"),
					},
				},
			},
			Implements: []ast.Vertex{
				&ast.Name{
					Parts: []ast.Vertex{
						&ast.NamePart{
							Val: []byte("Bar"),
						},
					},
				},
			},
			Stmts: []ast.Vertex{},
		},
		&ast.StmtClass{
			Modifiers: []ast.Vertex{
				&ast.Identifier{
					Val: []byte("final"),
				},
			},
			Name: &ast.Identifier{
				Val: []byte("Foo"),
			},
			Extends: &ast.Name{
				Parts: []ast.Vertex{
					&ast.NamePart{
						Val: []byte("ENUM"),
					},
				},
			},
			Stmts: []ast.Vertex{},
		},
		&ast.StmtFunction{
			Name: &ast.Identifier{
				Val: []byte("f"),
			},
			Params: []ast.Vertex{
				&ast.Parameter{
					Type: &ast.Name{
						Parts: []ast.Vertex{
							&ast.NamePart{
								Val: []byte("enum"),
							},
						},
					},
					Var: &ast.ExprVariable{
						Name: &ast.Identifier{
							Val: []byte("$e"),
						},
					},
				},
			},
			ReturnType: &ast.Name{
				Parts: []ast.Vertex{
					&ast.NamePart{
						Val: []byte("Enum"),
					},
				},
			},
			Stmts: []ast.Vertex{
				&ast.StmtReturn{
					Expr: &ast.ExprNew{
						Class: &ast.Name{
							Parts: []ast.Vertex{
								&ast.NamePart{
									Val: []byte("Enum"),
								},
							},
						},
					},
				},
			},
		},
		&ast.StmtExpression{
			Expr: &ast.ExprInstanceOf{
				Expr: &ast.ExprVariable{
					Name: &ast.Identifier{
						Val: []byte("$a"),
					},
				},
				Class: &ast.Name{
					Parts: []ast.Vertex{
						&ast.NamePart{
							Val: []byte("Enum"),
						},
					},
				},
			},
		},
		&ast.StmtEcho{
			Exprs: []ast.Vertex{
				&ast.ExprClassConstFetch{
					Class: &ast.Name{
						Parts: []ast.Vertex{
							&ast.NamePart{
								Val: []byte("Enum"),
							},
						},
					},
					Const: &ast.Identifier{
						Val: []byte("class"),
					},
				},
				&ast.ExprClassConstFetch{
					Class: &ast.Name{
						Parts: []ast.Vertex{
							&ast.NamePart{
								Val: []byte("Enum"),
							},
						},
					},
					Const: &ast.Identifier{
						Val: []byte("FOO"),
					},
				},
			},
		},
		&ast.StmtEnum{
			Name: &ast.Identifier{
				Val: []byte("Suit"),
			},
			Type: &ast.Name{
				Parts: []ast.Vertex{
					&ast.NamePart{
						Val: []byte("string"),
					},
				},
			},
			Stmts: []ast.Vertex{
				&ast.EnumCase{
					Name: &ast.Identifier{
						Val: []byte("H"),
					},
					Expr: &ast.ScalarString{
						Val: []byte("'h'"),
					},
				},
			},
		},
	},
},`

	suite.Run()
}

func TestEnumLoneCR(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	// Go drops "\r" from raw string literals.
	suite.Code = "<?php\nenum\rA {}\n"

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtEnum{
			Name: &ast.Identifier{
				Val: []byte("A"),
			},
			Stmts: []ast.Vertex{},
		},
	},
},`

	suite.Run()
}

func TestEnumAsClassName(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
class Enum {}
Enum::class;
$x instanceof Enum;
`

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtClass{
			Name: &ast.Identifier{
				Val: []byte("Enum"),
			},
			Stmts: []ast.Vertex{},
		},
		&ast.StmtExpression{
			Expr: &ast.ExprClassConstFetch{
				Class: &ast.Name{
					Parts: []ast.Vertex{
						&ast.NamePart{
							Val: []byte("Enum"),
						},
					},
				},
				Const: &ast.Identifier{
					Val: []byte("class"),
				},
			},
		},
		&ast.StmtExpression{
			Expr: &ast.ExprInstanceOf{
				Expr: &ast.ExprVariable{
					Name: &ast.Identifier{
						Val: []byte("$x"),
					},
				},
				Class: &ast.Name{
					Parts: []ast.Vertex{
						&ast.NamePart{
							Val: []byte("Enum"),
						},
					},
				},
			},
		},
	},
},`

	suite.Run()
}

func TestEnumCaseSemiReservedName(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
enum Foo {
	case Default;
	case List;
	case Public;
}
`

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtEnum{
			Name: &ast.Identifier{
				Val: []byte("Foo"),
			},
			Stmts: []ast.Vertex{
				&ast.EnumCase{
					Name: &ast.Identifier{
						Val: []byte("Default"),
					},
				},
				&ast.EnumCase{
					Name: &ast.Identifier{
						Val: []byte("List"),
					},
				},
				&ast.EnumCase{
					Name: &ast.Identifier{
						Val: []byte("Public"),
					},
				},
			},
		},
	},
},`

	suite.Run()
}

func TestReadonlyAsFunctionName(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
function readonly() {}
function &READONLY() {}
#[Attr]
function readonly(int $a) {}
readonly();
readonly(1, 2);
readonly(...);
readonly /* c */ ();
\N\readonly();
\readonly();
N\readonly();
namespace\readonly();
readonly class C {
	public readonly int $x;
	public readonly (A&B)|C $y;
}
#[Attr]
readonly class D {}
final readonly class E {}
readonly final class F {}
`

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtFunction{
			Name: &ast.Identifier{
				Val: []byte("readonly"),
			},
			Stmts: []ast.Vertex{},
		},
		&ast.StmtFunction{
			Name: &ast.Identifier{
				Val: []byte("READONLY"),
			},
			Stmts: []ast.Vertex{},
		},
		&ast.StmtFunction{
			AttrGroups: []ast.Vertex{
				&ast.AttributeGroup{
					Attrs: []ast.Vertex{
						&ast.Attribute{
							Name: &ast.Name{
								Parts: []ast.Vertex{
									&ast.NamePart{
										Val: []byte("Attr"),
									},
								},
							},
						},
					},
				},
			},
			Name: &ast.Identifier{
				Val: []byte("readonly"),
			},
			Params: []ast.Vertex{
				&ast.Parameter{
					Type: &ast.Name{
						Parts: []ast.Vertex{
							&ast.NamePart{
								Val: []byte("int"),
							},
						},
					},
					Var: &ast.ExprVariable{
						Name: &ast.Identifier{
							Val: []byte("$a"),
						},
					},
				},
			},
			Stmts: []ast.Vertex{},
		},
		&ast.StmtExpression{
			Expr: &ast.ExprFunctionCall{
				Function: &ast.Name{
					Parts: []ast.Vertex{
						&ast.NamePart{
							Val: []byte("readonly"),
						},
					},
				},
			},
		},
		&ast.StmtExpression{
			Expr: &ast.ExprFunctionCall{
				Function: &ast.Name{
					Parts: []ast.Vertex{
						&ast.NamePart{
							Val: []byte("readonly"),
						},
					},
				},
				Args: []ast.Vertex{
					&ast.Argument{
						Expr: &ast.ScalarLnumber{
							Val: []byte("1"),
						},
					},
					&ast.Argument{
						Expr: &ast.ScalarLnumber{
							Val: []byte("2"),
						},
					},
				},
			},
		},
		&ast.StmtExpression{
			Expr: &ast.ExprFunctionCall{
				Function: &ast.Name{
					Parts: []ast.Vertex{
						&ast.NamePart{
							Val: []byte("readonly"),
						},
					},
				},
			},
		},
		&ast.StmtExpression{
			Expr: &ast.ExprFunctionCall{
				Function: &ast.Name{
					Parts: []ast.Vertex{
						&ast.NamePart{
							Val: []byte("readonly"),
						},
					},
				},
			},
		},
		&ast.StmtExpression{
			Expr: &ast.ExprFunctionCall{
				Function: &ast.NameFullyQualified{
					Parts: []ast.Vertex{
						&ast.NamePart{
							Val: []byte("N"),
						},
						&ast.NamePart{
							Val: []byte("readonly"),
						},
					},
				},
			},
		},
		&ast.StmtExpression{
			Expr: &ast.ExprFunctionCall{
				Function: &ast.NameFullyQualified{
					Parts: []ast.Vertex{
						&ast.NamePart{
							Val: []byte("readonly"),
						},
					},
				},
			},
		},
		&ast.StmtExpression{
			Expr: &ast.ExprFunctionCall{
				Function: &ast.Name{
					Parts: []ast.Vertex{
						&ast.NamePart{
							Val: []byte("N"),
						},
						&ast.NamePart{
							Val: []byte("readonly"),
						},
					},
				},
			},
		},
		&ast.StmtExpression{
			Expr: &ast.ExprFunctionCall{
				Function: &ast.NameRelative{
					Parts: []ast.Vertex{
						&ast.NamePart{
							Val: []byte("readonly"),
						},
					},
				},
			},
		},
		&ast.StmtClass{
			Modifiers: []ast.Vertex{
				&ast.Identifier{
					Val: []byte("readonly"),
				},
			},
			Name: &ast.Identifier{
				Val: []byte("C"),
			},
			Stmts: []ast.Vertex{
				&ast.StmtPropertyList{
					Modifiers: []ast.Vertex{
						&ast.Identifier{
							Val: []byte("public"),
						},
						&ast.Identifier{
							Val: []byte("readonly"),
						},
					},
					Type: &ast.Name{
						Parts: []ast.Vertex{
							&ast.NamePart{
								Val: []byte("int"),
							},
						},
					},
					Props: []ast.Vertex{
						&ast.StmtProperty{
							Var: &ast.ExprVariable{
								Name: &ast.Identifier{
									Val: []byte("$x"),
								},
							},
						},
					},
				},
				&ast.StmtPropertyList{
					Modifiers: []ast.Vertex{
						&ast.Identifier{
							Val: []byte("public"),
						},
						&ast.Identifier{
							Val: []byte("readonly"),
						},
					},
					Type: &ast.Union{
						Types: []ast.Vertex{
							&ast.Intersection{
								Types: []ast.Vertex{
									&ast.Name{
										Parts: []ast.Vertex{
											&ast.NamePart{
												Val: []byte("A"),
											},
										},
									},
									&ast.Name{
										Parts: []ast.Vertex{
											&ast.NamePart{
												Val: []byte("B"),
											},
										},
									},
								},
							},
							&ast.Name{
								Parts: []ast.Vertex{
									&ast.NamePart{
										Val: []byte("C"),
									},
								},
							},
						},
					},
					Props: []ast.Vertex{
						&ast.StmtProperty{
							Var: &ast.ExprVariable{
								Name: &ast.Identifier{
									Val: []byte("$y"),
								},
							},
						},
					},
				},
			},
		},
		&ast.StmtClass{
			AttrGroups: []ast.Vertex{
				&ast.AttributeGroup{
					Attrs: []ast.Vertex{
						&ast.Attribute{
							Name: &ast.Name{
								Parts: []ast.Vertex{
									&ast.NamePart{
										Val: []byte("Attr"),
									},
								},
							},
						},
					},
				},
			},
			Modifiers: []ast.Vertex{
				&ast.Identifier{
					Val: []byte("readonly"),
				},
			},
			Name: &ast.Identifier{
				Val: []byte("D"),
			},
			Stmts: []ast.Vertex{},
		},
		&ast.StmtClass{
			Modifiers: []ast.Vertex{
				&ast.Identifier{
					Val: []byte("final"),
				},
				&ast.Identifier{
					Val: []byte("readonly"),
				},
			},
			Name: &ast.Identifier{
				Val: []byte("E"),
			},
			Stmts: []ast.Vertex{},
		},
		&ast.StmtClass{
			Modifiers: []ast.Vertex{
				&ast.Identifier{
					Val: []byte("readonly"),
				},
				&ast.Identifier{
					Val: []byte("final"),
				},
			},
			Name: &ast.Identifier{
				Val: []byte("F"),
			},
			Stmts: []ast.Vertex{},
		},
	},
},`

	suite.Run()
}

func TestReadonlyFunctionCallPosition(t *testing.T) {
	src := `<?php function readonly() {} readonly(1);`
	var errs []*errors.Error
	root, err := parser.Parse([]byte(src), conf.Config{
		Version:          &version.Version{Major: 8, Minor: 1},
		ErrorHandlerFunc: func(e *errors.Error) { errs = append(errs, e) },
	})
	assert.NilError(t, err)
	assert.Equal(t, len(errs), 0)

	fn := root.(*ast.Root).Stmts[0].(*ast.StmtFunction)
	fnName := fn.Name.(*ast.Identifier)
	assert.Equal(t, src[fnName.Position.StartPos:fnName.Position.EndPos], "readonly")

	call := root.(*ast.Root).Stmts[1].(*ast.StmtExpression).Expr.(*ast.ExprFunctionCall)
	assert.DeepEqual(t, call.Position, position.NewPosition(1, 1, 29, 40))
	assert.Equal(t, src[call.Position.StartPos:call.Position.EndPos], "readonly(1)")
	callName := call.Function.(*ast.Name)
	assert.Equal(t, src[callName.Position.StartPos:callName.Position.EndPos], "readonly")
}

func TestReadonlyFunctionContexts(t *testing.T) {
	src := `<?php
namespace N {
	use function N\readonly;
	use function N\readonly as ro;
	function readonly() { return readonly()->x + readonly()[0]; }
	readonly class C {
		public readonly int $x;
		public function m() {
			readonly();
			\N\readonly();
			namespace\readonly();
		}
	}
}
`
	var errs []*errors.Error
	_, err := parser.Parse([]byte(src), conf.Config{
		Version:          &version.Version{Major: 8, Minor: 1},
		ErrorHandlerFunc: func(e *errors.Error) { errs = append(errs, e) },
	})
	assert.NilError(t, err)
	assert.Equal(t, len(errs), 0)
}

func TestReadonlyDisallowedNames(t *testing.T) {
	for _, src := range []string{
		`<?php class readonly {}`,
		`<?php const readonly = 1;`,
	} {
		var errs []*errors.Error
		_, err := parser.Parse([]byte(src), conf.Config{
			Version:          &version.Version{Major: 8, Minor: 1},
			ErrorHandlerFunc: func(e *errors.Error) { errs = append(errs, e) },
		})
		assert.NilError(t, err)
		assert.Assert(t, len(errs) > 0, "expected parse error for %s", src)
	}
}
