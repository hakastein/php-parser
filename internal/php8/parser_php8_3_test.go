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

func TestClassConstType(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
interface Foo {
	const int A = 1;
	public const string|null DEFAULT = null;
}
`

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtInterface{
			Name: &ast.Identifier{
				Val: []byte("Foo"),
			},
			Stmts: []ast.Vertex{
				&ast.StmtClassConstList{
					Type: &ast.Name{
						Parts: []ast.Vertex{
							&ast.NamePart{
								Val: []byte("int"),
							},
						},
					},
					Consts: []ast.Vertex{
						&ast.StmtConstant{
							Name: &ast.Identifier{
								Val: []byte("A"),
							},
							Expr: &ast.ScalarLnumber{
								Val: []byte("1"),
							},
						},
					},
				},
				&ast.StmtClassConstList{
					Modifiers: []ast.Vertex{
						&ast.Identifier{
							Val: []byte("public"),
						},
					},
					Type: &ast.Union{
						Types: []ast.Vertex{
							&ast.Name{
								Parts: []ast.Vertex{
									&ast.NamePart{
										Val: []byte("string"),
									},
								},
							},
							&ast.Name{
								Parts: []ast.Vertex{
									&ast.NamePart{
										Val: []byte("null"),
									},
								},
							},
						},
					},
					Consts: []ast.Vertex{
						&ast.StmtConstant{
							Name: &ast.Identifier{
								Val: []byte("DEFAULT"),
							},
							Expr: &ast.ExprConstFetch{
								Const: &ast.Name{
									Parts: []ast.Vertex{
										&ast.NamePart{
											Val: []byte("null"),
										},
									},
								},
							},
						},
					},
				},
			},
		},
	},
},`

	suite.Run()
}

func TestAnonymousClassReadonlyModifier(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
new readonly class {};
`

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtExpression{
			Expr: &ast.ExprNew{
				Class: &ast.StmtClass{
					Modifiers: []ast.Vertex{
						&ast.Identifier{
							Val: []byte("readonly"),
						},
					},
					Stmts: []ast.Vertex{},
				},
			},
		},
	},
},`

	suite.Run()
}

func TestDynamicClassConstFetch(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
Foo::{$n};
static::{'X'};
$c::{$a . $b};
Foo::{$n}();
`

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtExpression{
			Expr: &ast.ExprClassConstFetch{
				Class: &ast.Name{
					Parts: []ast.Vertex{
						&ast.NamePart{
							Val: []byte("Foo"),
						},
					},
				},
				Const: &ast.ExprVariable{
					Name: &ast.Identifier{
						Val: []byte("$n"),
					},
				},
			},
		},
		&ast.StmtExpression{
			Expr: &ast.ExprClassConstFetch{
				Class: &ast.Identifier{
					Val: []byte("static"),
				},
				Const: &ast.ScalarString{
					Val: []byte("'X'"),
				},
			},
		},
		&ast.StmtExpression{
			Expr: &ast.ExprClassConstFetch{
				Class: &ast.ExprVariable{
					Name: &ast.Identifier{
						Val: []byte("$c"),
					},
				},
				Const: &ast.ExprBinaryConcat{
					Left: &ast.ExprVariable{
						Name: &ast.Identifier{
							Val: []byte("$a"),
						},
					},
					Right: &ast.ExprVariable{
						Name: &ast.Identifier{
							Val: []byte("$b"),
						},
					},
				},
			},
		},
		&ast.StmtExpression{
			Expr: &ast.ExprStaticCall{
				Class: &ast.Name{
					Parts: []ast.Vertex{
						&ast.NamePart{
							Val: []byte("Foo"),
						},
					},
				},
				Call: &ast.ExprBrackets{
					Expr: &ast.ExprVariable{
						Name: &ast.Identifier{
							Val: []byte("$n"),
						},
					},
				},
			},
		},
	},
},`

	suite.Run()
}

func TestDynamicClassConstFetchPosition(t *testing.T) {
	src := `<?php Foo::{$n};`
	var errs []*errors.Error
	root, err := parser.Parse([]byte(src), conf.Config{
		Version:          &version.Version{Major: 8, Minor: 1},
		ErrorHandlerFunc: func(e *errors.Error) { errs = append(errs, e) },
	})
	assert.NilError(t, err)
	assert.Equal(t, len(errs), 0)

	fetch := root.(*ast.Root).Stmts[0].(*ast.StmtExpression).Expr.(*ast.ExprClassConstFetch)
	assert.DeepEqual(t, fetch.Position, position.NewPosition(1, 1, 6, 15))
	assert.Equal(t, src[fetch.Position.StartPos:fetch.Position.EndPos], "Foo::{$n}")
	assert.Equal(t, string(fetch.OpenCurlyBracketTkn.Value), "{")
	assert.Equal(t, string(fetch.CloseCurlyBracketTkn.Value), "}")
}
