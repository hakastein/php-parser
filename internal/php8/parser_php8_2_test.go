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

func TestClassReadonlyModifier(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
readonly class Foo {
	public string $a;
}

final readonly class Boo {
	public string $a;
}
`

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtClass{
			Modifiers: []ast.Vertex{
				&ast.Identifier{
					Val: []byte("readonly"),
				},
			},
			Name: &ast.Identifier{
				Val: []byte("Foo"),
			},
			Stmts: []ast.Vertex{
				&ast.StmtPropertyList{
					Modifiers: []ast.Vertex{
						&ast.Identifier{
							Val: []byte("public"),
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
			},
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
				Val: []byte("Boo"),
			},
			Stmts: []ast.Vertex{
				&ast.StmtPropertyList{
					Modifiers: []ast.Vertex{
						&ast.Identifier{
							Val: []byte("public"),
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
			},
		},
	},
},`

	suite.Run()
}

func TestDNFTypes(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
class Foo {
	public const (A&B)|null C = null;
	public (A&B)|null $prop;

	public function __construct(
		public (A&B)|null $promoted,
	) {}

	public function f((A&B)|(C&D)|E $x): (static&A)|null {}
}
`

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtClass{
			Name: &ast.Identifier{
				Val: []byte("Foo"),
			},
			Stmts: []ast.Vertex{
				&ast.StmtClassConstList{
					Modifiers: []ast.Vertex{
						&ast.Identifier{
							Val: []byte("public"),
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
										Val: []byte("null"),
									},
								},
							},
						},
					},
					Consts: []ast.Vertex{
						&ast.StmtConstant{
							Name: &ast.Identifier{
								Val: []byte("C"),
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
				&ast.StmtPropertyList{
					Modifiers: []ast.Vertex{
						&ast.Identifier{
							Val: []byte("public"),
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
										Val: []byte("null"),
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
									Val: []byte("public"),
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
												Val: []byte("null"),
											},
										},
									},
								},
							},
							Var: &ast.ExprVariable{
								Name: &ast.Identifier{
									Val: []byte("$promoted"),
								},
							},
						},
					},
					Stmt: &ast.StmtStmtList{
						Stmts: []ast.Vertex{},
					},
				},
				&ast.StmtClassMethod{
					Modifiers: []ast.Vertex{
						&ast.Identifier{
							Val: []byte("public"),
						},
					},
					Name: &ast.Identifier{
						Val: []byte("f"),
					},
					Params: []ast.Vertex{
						&ast.Parameter{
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
									&ast.Intersection{
										Types: []ast.Vertex{
											&ast.Name{
												Parts: []ast.Vertex{
													&ast.NamePart{
														Val: []byte("C"),
													},
												},
											},
											&ast.Name{
												Parts: []ast.Vertex{
													&ast.NamePart{
														Val: []byte("D"),
													},
												},
											},
										},
									},
									&ast.Name{
										Parts: []ast.Vertex{
											&ast.NamePart{
												Val: []byte("E"),
											},
										},
									},
								},
							},
							Var: &ast.ExprVariable{
								Name: &ast.Identifier{
									Val: []byte("$x"),
								},
							},
						},
					},
					ReturnType: &ast.Union{
						Types: []ast.Vertex{
							&ast.Intersection{
								Types: []ast.Vertex{
									&ast.Identifier{
										Val: []byte("static"),
									},
									&ast.Name{
										Parts: []ast.Vertex{
											&ast.NamePart{
												Val: []byte("A"),
											},
										},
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

func TestDNFTypeGroupPosition(t *testing.T) {
	src := `<?php function f((A&B)|null $x) {}`
	var errs []*errors.Error
	root, err := parser.Parse([]byte(src), conf.Config{
		Version:          &version.Version{Major: 8, Minor: 1},
		ErrorHandlerFunc: func(e *errors.Error) { errs = append(errs, e) },
	})
	assert.NilError(t, err)
	assert.Equal(t, len(errs), 0)

	fn := root.(*ast.Root).Stmts[0].(*ast.StmtFunction)
	union := fn.Params[0].(*ast.Parameter).Type.(*ast.Union)
	inter := union.Types[0].(*ast.Intersection)

	assert.DeepEqual(t, union.Position, position.NewPosition(1, 1, 17, 27))
	assert.DeepEqual(t, inter.Position, position.NewPosition(1, 1, 17, 22))
	assert.Equal(t, src[inter.Position.StartPos:inter.Position.EndPos], "(A&B)")
	assert.Equal(t, string(inter.OpenParenthesisTkn.Value), "(")
	assert.Equal(t, string(inter.CloseParenthesisTkn.Value), ")")
}

func TestBareParenthesizedIntersectionTypeError(t *testing.T) {
	cases := []struct {
		name string
		code string
	}{
		{"parameter", `<?php function f((A&B) $x) {}`},
		{"return", `<?php function f(): (A&B) {}`},
		{"property", `<?php class Foo { public (A&B) $x; }`},
		{"class const", `<?php class Foo { public const (A&B) X = null; }`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var errs []*errors.Error
			_, err := parser.Parse([]byte(tc.code), conf.Config{
				Version:          &version.Version{Major: 8, Minor: 1},
				ErrorHandlerFunc: func(e *errors.Error) { errs = append(errs, e) },
			})
			assert.NilError(t, err)
			assert.Assert(t, len(errs) > 0, "expected syntax error for %s", tc.code)
		})
	}
}
