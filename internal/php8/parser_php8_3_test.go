package php8_test

import (
	"testing"

	"github.com/VKCOM/php-parser/internal/tester"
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
