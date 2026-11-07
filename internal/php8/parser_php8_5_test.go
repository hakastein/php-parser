package php8_test

import (
	"testing"

	"github.com/VKCOM/php-parser/internal/tester"
)

func TestFunctionNamedClone(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
function clone(object $object): object {}
`

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtFunction{
			Name: &ast.Identifier{
				Val: []byte("clone"),
			},
			Params: []ast.Vertex{
				&ast.Parameter{
					Type: &ast.Name{
						Parts: []ast.Vertex{
							&ast.NamePart{
								Val: []byte("object"),
							},
						},
					},
					Var: &ast.ExprVariable{
						Name: &ast.Identifier{
							Val: []byte("$object"),
						},
					},
				},
			},
			ReturnType: &ast.Name{
				Parts: []ast.Vertex{
					&ast.NamePart{
						Val: []byte("object"),
					},
				},
			},
			Stmts: []ast.Vertex{},
		},
	},
},`

	suite.Run()
}

func TestConstAttributes(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
#[Deprecated]
const FOO = 1;
`

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtConstList{
			AttrGroups: []ast.Vertex{
				&ast.AttributeGroup{
					Attrs: []ast.Vertex{
						&ast.Attribute{
							Name: &ast.Name{
								Parts: []ast.Vertex{
									&ast.NamePart{
										Val: []byte("Deprecated"),
									},
								},
							},
						},
					},
				},
			},
			Consts: []ast.Vertex{
				&ast.StmtConstant{
					Name: &ast.Identifier{
						Val: []byte("FOO"),
					},
					Expr: &ast.ScalarLnumber{
						Val: []byte("1"),
					},
				},
			},
		},
	},
},`

	suite.Run()
}
