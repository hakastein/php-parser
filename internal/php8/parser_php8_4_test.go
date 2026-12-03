package php8_test

import (
	"testing"

	"github.com/VKCOM/php-parser/internal/tester"
)

func TestPropertyHooks(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
class Foo {
	public string $a {
		get => $this->a;
		set(string $value) { $this->a = $value; }
	}
	public array $b { #[Bar] final &get {} }
}
interface Baz {
	public int $c { get; }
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
					Hooks: []ast.Vertex{
						&ast.PropertyHook{
							Name: &ast.Identifier{
								Val: []byte("get"),
							},
							Expr: &ast.ExprPropertyFetch{
								Var: &ast.ExprVariable{
									Name: &ast.Identifier{
										Val: []byte("$this"),
									},
								},
								Prop: &ast.Identifier{
									Val: []byte("a"),
								},
							},
						},
						&ast.PropertyHook{
							Name: &ast.Identifier{
								Val: []byte("set"),
							},
							Params: []ast.Vertex{
								&ast.Parameter{
									Type: &ast.Name{
										Parts: []ast.Vertex{
											&ast.NamePart{
												Val: []byte("string"),
											},
										},
									},
									Var: &ast.ExprVariable{
										Name: &ast.Identifier{
											Val: []byte("$value"),
										},
									},
								},
							},
							Stmt: &ast.StmtStmtList{
								Stmts: []ast.Vertex{
									&ast.StmtExpression{
										Expr: &ast.ExprAssign{
											Var: &ast.ExprPropertyFetch{
												Var: &ast.ExprVariable{
													Name: &ast.Identifier{
														Val: []byte("$this"),
													},
												},
												Prop: &ast.Identifier{
													Val: []byte("a"),
												},
											},
											Expr: &ast.ExprVariable{
												Name: &ast.Identifier{
													Val: []byte("$value"),
												},
											},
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
					Type: &ast.Identifier{
						Val: []byte("array"),
					},
					Props: []ast.Vertex{
						&ast.StmtProperty{
							Var: &ast.ExprVariable{
								Name: &ast.Identifier{
									Val: []byte("$b"),
								},
							},
						},
					},
					Hooks: []ast.Vertex{
						&ast.PropertyHook{
							AttrGroups: []ast.Vertex{
								&ast.AttributeGroup{
									Attrs: []ast.Vertex{
										&ast.Attribute{
											Name: &ast.Name{
												Parts: []ast.Vertex{
													&ast.NamePart{
														Val: []byte("Bar"),
													},
												},
											},
										},
									},
								},
							},
							Modifiers: []ast.Vertex{
								&ast.Identifier{
									Val: []byte("final"),
								},
							},
							Name: &ast.Identifier{
								Val: []byte("get"),
							},
							Stmt: &ast.StmtStmtList{
								Stmts: []ast.Vertex{},
							},
						},
					},
				},
			},
		},
		&ast.StmtInterface{
			Name: &ast.Identifier{
				Val: []byte("Baz"),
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
								Val: []byte("int"),
							},
						},
					},
					Props: []ast.Vertex{
						&ast.StmtProperty{
							Var: &ast.ExprVariable{
								Name: &ast.Identifier{
									Val: []byte("$c"),
								},
							},
						},
					},
					Hooks: []ast.Vertex{
						&ast.PropertyHook{
							Name: &ast.Identifier{
								Val: []byte("get"),
							},
							Stmt: &ast.StmtNop{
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

func TestPropertyHooksWithDefaultValue(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
class Foo {
	public string $a = 'x' {
		get => $this->a;
		set(string $v) { $this->a = $v; }
	}
	public int $b = self::DEFAULT {
		get => $this->b;
	}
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
							Expr: &ast.ScalarString{
								Val: []byte("'x'"),
							},
						},
					},
					Hooks: []ast.Vertex{
						&ast.PropertyHook{
							Name: &ast.Identifier{
								Val: []byte("get"),
							},
							Expr: &ast.ExprPropertyFetch{
								Var: &ast.ExprVariable{
									Name: &ast.Identifier{
										Val: []byte("$this"),
									},
								},
								Prop: &ast.Identifier{
									Val: []byte("a"),
								},
							},
						},
						&ast.PropertyHook{
							Name: &ast.Identifier{
								Val: []byte("set"),
							},
							Params: []ast.Vertex{
								&ast.Parameter{
									Type: &ast.Name{
										Parts: []ast.Vertex{
											&ast.NamePart{
												Val: []byte("string"),
											},
										},
									},
									Var: &ast.ExprVariable{
										Name: &ast.Identifier{
											Val: []byte("$v"),
										},
									},
								},
							},
							Stmt: &ast.StmtStmtList{
								Stmts: []ast.Vertex{
									&ast.StmtExpression{
										Expr: &ast.ExprAssign{
											Var: &ast.ExprPropertyFetch{
												Var: &ast.ExprVariable{
													Name: &ast.Identifier{
														Val: []byte("$this"),
													},
												},
												Prop: &ast.Identifier{
													Val: []byte("a"),
												},
											},
											Expr: &ast.ExprVariable{
												Name: &ast.Identifier{
													Val: []byte("$v"),
												},
											},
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
									Val: []byte("$b"),
								},
							},
							Expr: &ast.ExprClassConstFetch{
								Class: &ast.Name{
									Parts: []ast.Vertex{
										&ast.NamePart{
											Val: []byte("self"),
										},
									},
								},
								Const: &ast.Identifier{
									Val: []byte("DEFAULT"),
								},
							},
						},
					},
					Hooks: []ast.Vertex{
						&ast.PropertyHook{
							Name: &ast.Identifier{
								Val: []byte("get"),
							},
							Expr: &ast.ExprPropertyFetch{
								Var: &ast.ExprVariable{
									Name: &ast.Identifier{
										Val: []byte("$this"),
									},
								},
								Prop: &ast.Identifier{
									Val: []byte("b"),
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

func TestPromotedPropertyHooks(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
class Foo {
	public function __construct(
		public string $a { get => $this->a; },
		public string $b = 'x' { set(string $v) { $this->b = $v; } },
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
							Hooks: []ast.Vertex{
								&ast.PropertyHook{
									Name: &ast.Identifier{
										Val: []byte("get"),
									},
									Expr: &ast.ExprPropertyFetch{
										Var: &ast.ExprVariable{
											Name: &ast.Identifier{
												Val: []byte("$this"),
											},
										},
										Prop: &ast.Identifier{
											Val: []byte("a"),
										},
									},
								},
							},
						},
						&ast.Parameter{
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
							Var: &ast.ExprVariable{
								Name: &ast.Identifier{
									Val: []byte("$b"),
								},
							},
							DefaultValue: &ast.ScalarString{
								Val: []byte("'x'"),
							},
							Hooks: []ast.Vertex{
								&ast.PropertyHook{
									Name: &ast.Identifier{
										Val: []byte("set"),
									},
									Params: []ast.Vertex{
										&ast.Parameter{
											Type: &ast.Name{
												Parts: []ast.Vertex{
													&ast.NamePart{
														Val: []byte("string"),
													},
												},
											},
											Var: &ast.ExprVariable{
												Name: &ast.Identifier{
													Val: []byte("$v"),
												},
											},
										},
									},
									Stmt: &ast.StmtStmtList{
										Stmts: []ast.Vertex{
											&ast.StmtExpression{
												Expr: &ast.ExprAssign{
													Var: &ast.ExprPropertyFetch{
														Var: &ast.ExprVariable{
															Name: &ast.Identifier{
																Val: []byte("$this"),
															},
														},
														Prop: &ast.Identifier{
															Val: []byte("b"),
														},
													},
													Expr: &ast.ExprVariable{
														Name: &ast.Identifier{
															Val: []byte("$v"),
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

func TestAsymmetricVisibility(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
class Foo {
	public private(set) int $a;
	protected(set) string $b;
	public function __construct(public PROTECTED(SET) int $c) {}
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
							Val: []byte("public"),
						},
						&ast.Identifier{
							Val: []byte("private(set)"),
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
									Val: []byte("$a"),
								},
							},
						},
					},
				},
				&ast.StmtPropertyList{
					Modifiers: []ast.Vertex{
						&ast.Identifier{
							Val: []byte("protected(set)"),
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
									Val: []byte("$b"),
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
								&ast.Identifier{
									Val: []byte("PROTECTED(SET)"),
								},
							},
							Type: &ast.Name{
								Parts: []ast.Vertex{
									&ast.NamePart{
										Val: []byte("int"),
									},
								},
							},
							Var: &ast.ExprVariable{
								Name: &ast.Identifier{
									Val: []byte("$c"),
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

func TestNewWithoutParentheses(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
new Foo()->bar();
new Foo()::BAR;
new Foo()['baz'];
new class {}->qux;
`

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtExpression{
			Expr: &ast.ExprMethodCall{
				Var: &ast.ExprNew{
					Class: &ast.Name{
						Parts: []ast.Vertex{
							&ast.NamePart{
								Val: []byte("Foo"),
							},
						},
					},
				},
				Method: &ast.Identifier{
					Val: []byte("bar"),
				},
			},
		},
		&ast.StmtExpression{
			Expr: &ast.ExprClassConstFetch{
				Class: &ast.ExprNew{
					Class: &ast.Name{
						Parts: []ast.Vertex{
							&ast.NamePart{
								Val: []byte("Foo"),
							},
						},
					},
				},
				Const: &ast.Identifier{
					Val: []byte("BAR"),
				},
			},
		},
		&ast.StmtExpression{
			Expr: &ast.ExprArrayDimFetch{
				Var: &ast.ExprNew{
					Class: &ast.Name{
						Parts: []ast.Vertex{
							&ast.NamePart{
								Val: []byte("Foo"),
							},
						},
					},
				},
				Dim: &ast.ScalarString{
					Val: []byte("'baz'"),
				},
			},
		},
		&ast.StmtExpression{
			Expr: &ast.ExprPropertyFetch{
				Var: &ast.ExprNew{
					Class: &ast.StmtClass{
						Stmts: []ast.Vertex{},
					},
				},
				Prop: &ast.Identifier{
					Val: []byte("qux"),
				},
			},
		},
	},
},`

	suite.Run()
}

func TestFunctionNamedExit(t *testing.T) {
	suite := tester.NewParserDumpTestSuite(t)
	suite.UsePHP8()
	suite.Code = `<?php
function exit(string|int $status = 0): never {}
function die(): never {}
`

	suite.Expected = `&ast.Root{
	Stmts: []ast.Vertex{
		&ast.StmtFunction{
			Name: &ast.Identifier{
				Val: []byte("exit"),
			},
			Params: []ast.Vertex{
				&ast.Parameter{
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
										Val: []byte("int"),
									},
								},
							},
						},
					},
					Var: &ast.ExprVariable{
						Name: &ast.Identifier{
							Val: []byte("$status"),
						},
					},
					DefaultValue: &ast.ScalarLnumber{
						Val: []byte("0"),
					},
				},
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
		&ast.StmtFunction{
			Name: &ast.Identifier{
				Val: []byte("die"),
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
