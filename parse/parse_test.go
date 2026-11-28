package parse

import (
	"strings"
	"testing"
)

type parseTest struct {
	name     string
	input    string
	expected *ModuleNode
	err      string
}

const noError = ""

// Position testing isnt implemented
var noPos = Pos{0, 0}

func newParseTest(name, input string, expected *ModuleNode) parseTest {
	return parseTest{name, input, expected, noError}
}

func newErrorTest(name, input string, err string) parseTest {
	return parseTest{name, input, mkModule(), err}
}

func mkModule(nodes ...Node) *ModuleNode {
	l := NewModuleNode("", nodes...)

	return l
}

var parseTests = []parseTest{
	// Errors
	newErrorTest("unclosed block", "{% block test %}", `unclosed tag "block" starting on line 1, column 3`),
	newErrorTest("unclosed if", "{% if test %}", `unclosed tag "if" starting on line 1, column 3`),
	newErrorTest("unexpected end (function call)", "{{ func('arg1'", `unexpected end of input on line 1, column 14`),
	newErrorTest("unexpected end (unary operator)", "{{ -", `unexpected end of input on line 1, column 4`),
	newErrorTest("unexpected end (binary operator)", "{{ a %", `unexpected end of input on line 1, column 6`),
	newErrorTest("unclosed parenthesis", "{{ func(arg1 }}", `expected one of [PUNCTUATION, PARENS_CLOSE], got "ERROR" on line 1, column 13`),
	newErrorTest("unexpected punctuation", "{{ func(arg1? arg2) }}", `expected "PUNCTUATION", got "PARENS_CLOSE"`),

	// Valid
	newParseTest("text", "some text", mkModule(NewTextNode("some text", noPos))),
	newParseTest("hello", "Hello {{ name }}", mkModule(NewTextNode("Hello ", noPos), NewPrintNode(NewNameExpr("name", noPos), noPos))),
	newParseTest("string expr", "Hello {{ 'Tyler' }}", mkModule(NewTextNode("Hello ", noPos), NewPrintNode(NewStringExpr("Tyler", noPos), noPos))),
	newParseTest(
		"string interpolation",
		`{{ "Hello, #{greeting} #{name|titlecase}." }}`,
		mkModule(NewPrintNode(
			NewBinaryExpr(
				NewBinaryExpr(
					NewBinaryExpr(
						NewBinaryExpr(NewStringExpr("Hello, ", noPos), OpBinaryConcat, NewNameExpr("greeting", noPos), noPos),
						OpBinaryConcat,
						NewStringExpr(" ", noPos), noPos),
					OpBinaryConcat,
					NewFilterExpr("titlecase", []Expr{NewNameExpr("name", noPos)}, noPos), noPos),
				OpBinaryConcat,
				NewStringExpr(".", noPos), noPos),
			noPos)),
	),
	newParseTest(
		"simple tag",
		"{% block something %}Body{% endblock %}",
		mkModule(NewBlockNode("something", NewBodyNode(noPos, NewTextNode("Body", noPos)), noPos)),
	),
	newParseTest(
		"spaceless tag",
		"{% spaceless %}<div> <p>hi</p> </div>{% endspaceless %}",
		mkModule(NewSpacelessNode(NewBodyNode(noPos, NewTextNode("<div> <p>hi</p> </div>", noPos)), noPos)),
	),
	newParseTest(
		"is null desugars to a test",
		`{{ x is null }}`,
		mkModule(NewPrintNode(NewBinaryExpr(
			NewNameExpr("x", noPos), OpBinaryIs,
			NewTestExpr("null", []Expr{}, noPos), noPos), noPos)),
	),
	newParseTest(
		"is none desugars to the same test",
		`{{ x is none }}`,
		mkModule(NewPrintNode(NewBinaryExpr(
			NewNameExpr("x", noPos), OpBinaryIs,
			NewTestExpr("null", []Expr{}, noPos), noPos), noPos)),
	),
	newParseTest(
		"block with matching endblock name",
		"{% block something %}Body{% endblock something %}",
		mkModule(NewBlockNode("something", NewBodyNode(noPos, NewTextNode("Body", noPos)), noPos)),
	),
	newErrorTest(
		"block endblock name mismatch",
		"{% block something %}Body{% endblock other %}",
		`unexpected "other", expected "something"`,
	),
	newErrorTest(
		"block endblock non-name token",
		"{% block something %}Body{% endblock 42 %}",
		`expected "TAG_CLOSE", got "NUMBER"`,
	),
	newParseTest(
		"if",
		"{% if something %}Do Something{% endif %}",
		mkModule(NewIfNode(NewNameExpr("something", noPos), NewBodyNode(noPos, NewTextNode("Do Something", noPos)), NewBodyNode(noPos), noPos)),
	),
	newParseTest(
		"if else",
		"{% if something %}Do Something{% else %}Another thing{% endif %}",
		mkModule(NewIfNode(NewNameExpr("something", noPos), NewBodyNode(noPos, NewTextNode("Do Something", noPos)), NewBodyNode(noPos, NewTextNode("Another thing", noPos)), noPos)),
	),
	newParseTest(
		"if elseif else",
		"{% if something %}Do Something{% elseif another %}Another thing{% else %}Final thing{% endif %}",
		mkModule(NewIfNode(
			NewNameExpr("something", noPos),
			NewBodyNode(noPos, NewTextNode("Do Something", noPos)),
			NewBodyNode(noPos, NewIfNode(
				NewNameExpr("another", noPos),
				NewBodyNode(noPos, NewTextNode("Another thing", noPos)),
				NewBodyNode(noPos, NewTextNode("Final thing", noPos)),
				noPos)),
			noPos)),
	),
	newParseTest(
		"nested if",
		"{% if something %}Do {% if another %}something {% endif %} finally{% endif %}",
		mkModule(NewIfNode(
			NewNameExpr("something", noPos),
			NewBodyNode(noPos,
				NewTextNode("Do ", noPos),
				NewIfNode(
					NewNameExpr("another", noPos),
					NewBodyNode(noPos, NewTextNode("something ", noPos)),
					NewBodyNode(noPos),
					noPos),
				NewTextNode(" finally", noPos)),
			NewBodyNode(noPos),
			noPos)),
	),
	newParseTest(
		"function expr",
		"{{ func('arg1', arg2) }}",
		mkModule(NewPrintNode(NewFuncExpr("func", []Expr{NewStringExpr("arg1", noPos), NewNameExpr("arg2", noPos)}, noPos), noPos)),
	),
	newParseTest(
		"extends statement",
		"{% extends '::base.html.twig' %}",
		mkModule(NewExtendsNode(NewStringExpr("::base.html.twig", noPos), noPos)),
	),
	newParseTest(
		"basic binary operation",
		"{{ something + else }}",
		mkModule(NewPrintNode(NewBinaryExpr(NewNameExpr("something", noPos), OpBinaryAdd, NewNameExpr("else", noPos), noPos), noPos)),
	),
	newParseTest(
		"number literal binary operation",
		"{{ 4.123 + else - test }}",
		mkModule(NewPrintNode(NewBinaryExpr(NewBinaryExpr(NewNumberExpr("4.123", noPos), OpBinaryAdd, NewNameExpr("else", noPos), noPos), OpBinarySubtract, NewNameExpr("test", noPos), noPos), noPos)),
	),
	newParseTest(
		"parenthesis grouping expression",
		"{{ (4 + else) / 10 }}",
		mkModule(NewPrintNode(NewBinaryExpr(NewGroupExpr(NewBinaryExpr(NewNumberExpr("4", noPos), OpBinaryAdd, NewNameExpr("else", noPos), noPos), noPos), OpBinaryDivide, NewNumberExpr("10", noPos), noPos), noPos)),
	),
	newParseTest(
		"correct order of operations",
		"{{ 10 + 5 / 5 }}",
		mkModule(NewPrintNode(NewBinaryExpr(NewNumberExpr("10", noPos), OpBinaryAdd, NewBinaryExpr(NewNumberExpr("5", noPos), OpBinaryDivide, NewNumberExpr("5", noPos), noPos), noPos), noPos)),
	),
	newParseTest(
		"correct order of operations 2",
		"{{ 10 / 5 + 5 }}",
		mkModule(NewPrintNode(NewBinaryExpr(NewBinaryExpr(NewNumberExpr("10", noPos), OpBinaryDivide, NewNumberExpr("5", noPos), noPos), OpBinaryAdd, NewNumberExpr("5", noPos), noPos), noPos)),
	),
	newParseTest(
		"correct ** associativity",
		"{{ 10 ** 2 ** 5 }}",
		mkModule(NewPrintNode(NewBinaryExpr(NewNumberExpr("10", noPos), OpBinaryPower, NewBinaryExpr(NewNumberExpr("2", noPos), OpBinaryPower, NewNumberExpr("5", noPos), noPos), noPos), noPos)),
	),
	newParseTest(
		"extended binary expression",
		"{{ 5 + 10 + 15 * 12 / 4 }}",
		mkModule(NewPrintNode(NewBinaryExpr(NewBinaryExpr(NewNumberExpr("5", noPos), OpBinaryAdd, NewNumberExpr("10", noPos), noPos), OpBinaryAdd, NewBinaryExpr(NewBinaryExpr(NewNumberExpr("15", noPos), OpBinaryMultiply, NewNumberExpr("12", noPos), noPos), OpBinaryDivide, NewNumberExpr("4", noPos), noPos), noPos), noPos)),
	),
	newParseTest(
		"unary not expression",
		"{{ not something }}",
		mkModule(NewPrintNode(NewUnaryExpr(OpUnaryNot, NewNameExpr("something", noPos), noPos), noPos)),
	),
	newParseTest(
		"dot notation accessor",
		"{{ something.another.else }}",
		mkModule(NewPrintNode(NewGetAttrExpr(NewGetAttrExpr(NewNameExpr("something", noPos), NewStringExpr("another", noPos), []Expr{}, noPos), NewStringExpr("else", noPos), []Expr{}, noPos), noPos)),
	),
	newParseTest(
		"explicit method call",
		"{{ something.doThing('arg1', arg2) }}",
		mkModule(NewPrintNode(NewGetAttrExpr(NewNameExpr("something", noPos), NewStringExpr("doThing", noPos), []Expr{NewStringExpr("arg1", noPos), NewNameExpr("arg2", noPos)}, noPos), noPos)),
	),
	newParseTest(
		"dot notation array access mix",
		"{{ something().another['test'].further }}",
		mkModule(NewPrintNode(NewGetAttrExpr(NewGetAttrExpr(NewGetAttrExpr(NewFuncExpr("something", []Expr{}, noPos), NewStringExpr("another", noPos), []Expr{}, noPos), NewStringExpr("test", noPos), []Expr{}, noPos), NewStringExpr("further", noPos), []Expr{}, noPos), noPos)),
	),
	newParseTest(
		"basic filter",
		"{{ something|default('another') }}",
		mkModule(NewPrintNode(NewFilterExpr("default", []Expr{NewNameExpr("something", noPos), NewStringExpr("another", noPos)}, noPos), noPos)),
	),
	newParseTest(
		"filter with no args",
		"{{ something|default }}",
		mkModule(NewPrintNode(NewFilterExpr("default", []Expr{NewNameExpr("something", noPos)}, noPos), noPos)),
	),
	newParseTest(
		"basic for loop",
		"{% for val in 1..10 %}body{% endfor %}",
		mkModule(NewForNode("", "val", NewBinaryExpr(NewNumberExpr("1", noPos), OpBinaryRange, NewNumberExpr("10", noPos), noPos), NewBodyNode(noPos, NewTextNode("body", noPos)), NewBodyNode(noPos), noPos)),
	),
	newParseTest(
		"for loop",
		"{% for k, val in something if val %}body{% else %}No results.{% endfor %}",
		mkModule(NewForNode("k", "val", NewNameExpr("something", noPos), NewIfNode(NewNameExpr("val", noPos), NewBodyNode(noPos, NewTextNode("body", noPos)), NewBodyNode(noPos), noPos), NewBodyNode(noPos, NewTextNode("No results.", noPos)), noPos)),
	),
	newParseTest(
		"include",
		"{% include '::_subnav.html.twig' %}",
		mkModule(NewIncludeNode(NewStringExpr("::_subnav.html.twig", noPos), nil, false, noPos)),
	),
	newParseTest(
		"include with",
		"{% include '::_subnav.html.twig' with var %}",
		mkModule(NewIncludeNode(NewStringExpr("::_subnav.html.twig", noPos), NewNameExpr("var", noPos), false, noPos)),
	),
	newParseTest(
		"include with only",
		"{% include '::_subnav.html.twig' with var only %}",
		mkModule(NewIncludeNode(NewStringExpr("::_subnav.html.twig", noPos), NewNameExpr("var", noPos), true, noPos)),
	),
	newParseTest(
		"include only",
		"{% include '::_subnav.html.twig' only %}",
		mkModule(NewIncludeNode(NewStringExpr("::_subnav.html.twig", noPos), nil, true, noPos)),
	),
	newParseTest(
		"include ignore missing",
		"{% include 'optional.twig' ignore missing %}",
		mkModule(NewIncludeNodeWithOptions(NewStringExpr("optional.twig", noPos), nil, false, true, noPos)),
	),
	newParseTest(
		"include array",
		"{% include ['a.twig', 'b.twig'] %}",
		mkModule(NewIncludeNode(
			NewArrayExpr(noPos, NewStringExpr("a.twig", noPos), NewStringExpr("b.twig", noPos)),
			nil, false, noPos,
		)),
	),
	newParseTest(
		"include array ignore missing",
		"{% include ['a.twig', 'b.twig'] ignore missing %}",
		mkModule(NewIncludeNodeWithOptions(
			NewArrayExpr(noPos, NewStringExpr("a.twig", noPos), NewStringExpr("b.twig", noPos)),
			nil, false, true, noPos,
		)),
	),
	newParseTest(
		"include all modifiers",
		"{% include ['a.twig', 'b.twig'] ignore missing with var only %}",
		mkModule(NewIncludeNodeWithOptions(
			NewArrayExpr(noPos, NewStringExpr("a.twig", noPos), NewStringExpr("b.twig", noPos)),
			NewNameExpr("var", noPos), true, true, noPos,
		)),
	),
	newErrorTest(
		"include ignore without missing",
		"{% include 'a.twig' ignore %}",
		`expected "missing"`,
	),
	newErrorTest(
		"include missing without ignore",
		"{% include 'a.twig' missing %}",
		`unexpected token "NAME"`,
	),
	newErrorTest(
		"include ignore missing after with (wrong order)",
		"{% include 'a.twig' with var ignore missing %}",
		`unexpected token "NAME"`,
	),
	newParseTest(
		"embed",
		"{% embed '::_modal.html.twig' %}{% block title %}Hello{% endblock %}{% endembed  %}",
		mkModule(NewEmbedNode(NewStringExpr("::_modal.html.twig", noPos), nil, false, map[string]*BlockNode{"title": NewBlockNode("title", NewBodyNode(noPos, NewTextNode("Hello", noPos)), noPos)}, noPos)),
	),
	newParseTest(
		"null",
		"{{ null }}{{ NONE }}{{ NULL }}{{ none }}",
		mkModule(NewPrintNode(NewNullExpr(noPos), noPos), NewPrintNode(NewNullExpr(noPos), noPos), NewPrintNode(NewNullExpr(noPos), noPos), NewPrintNode(NewNullExpr(noPos), noPos)),
	),
	newParseTest(
		"boolean",
		"{{ true }}{{ TRUE }}{{ false }}{{ FALSE }}",
		mkModule(NewPrintNode(NewBoolExpr(true, noPos), noPos), NewPrintNode(NewBoolExpr(true, noPos), noPos), NewPrintNode(NewBoolExpr(false, noPos), noPos), NewPrintNode(NewBoolExpr(false, noPos), noPos)),
	),
	newParseTest(
		"unary then getattr",
		"{% if not loop.last %}{% endif %}",
		mkModule(NewIfNode(NewUnaryExpr(OpUnaryNot, NewGetAttrExpr(NewNameExpr("loop", noPos), NewStringExpr("last", noPos), []Expr{}, noPos), noPos), NewBodyNode(noPos), NewBodyNode(noPos), noPos)),
	),
	newParseTest(
		"binary expr if",
		"<option{% if script.Type == 'Javascript' %} selected{% endif %}>Javascript</option>",
		mkModule(NewTextNode("<option", noPos), NewIfNode(NewBinaryExpr(NewGetAttrExpr(NewNameExpr("script", noPos), NewStringExpr("Type", noPos), []Expr{}, noPos), OpBinaryEqual, NewStringExpr("Javascript", noPos), noPos), NewBodyNode(noPos, NewTextNode(" selected", noPos)), NewBodyNode(noPos), noPos), NewTextNode(">Javascript</option>", noPos)),
	),
	newParseTest(
		"test parsing",
		"{{ animal is mammal }}{{ 10 is not divisible by(3) }}",
		mkModule(NewPrintNode(NewBinaryExpr(NewNameExpr("animal", noPos), OpBinaryIs, NewTestExpr("mammal", []Expr{}, noPos), noPos), noPos), NewPrintNode(NewBinaryExpr(NewNumberExpr("10", noPos), OpBinaryIsNot, NewTestExpr("divisible by", []Expr{NewNumberExpr("3", noPos)}, noPos), noPos), noPos)),
	),
	newParseTest(
		"comment",
		"But{# This is a test #} not this.",
		mkModule(NewTextNode("But", noPos), NewCommentNode(" This is a test ", noPos), NewTextNode(" not this.", noPos)),
	),
	newParseTest(
		"use statement",
		"{% use '::blocks.html.twig' %}",
		mkModule(NewUseNode(NewStringExpr("::blocks.html.twig", noPos), map[string]string{}, noPos)),
	),
	newParseTest(
		"use statement with one alias",
		"{% use '::blocks.html.twig' with form_input as base_input %}",
		mkModule(NewUseNode(NewStringExpr("::blocks.html.twig", noPos), map[string]string{"form_input": "base_input"}, noPos)),
	),
	newParseTest(
		"use statement with muiltiple aliases",
		"{% use '::blocks.html.twig' with form_input as base_input, form_radio as base_radio %}",
		mkModule(NewUseNode(NewStringExpr("::blocks.html.twig", noPos), map[string]string{"form_input": "base_input", "form_radio": "base_radio"}, noPos)),
	),
	newParseTest(
		"set statement",
		"{% set varn = 'test' %}",
		mkModule(NewSetNode("varn", NewStringExpr("test", noPos), noPos)),
	),
	newParseTest(
		"set statement with a body",
		"{% set varg %}some value{% endset %}",
		mkModule(NewSetNode("varg", NewBodyNode(noPos, NewTextNode("some value", noPos)), noPos)),
	),
	newParseTest(
		"do statement",
		"{% do somefunc() %}",
		mkModule(NewDoNode(NewFuncExpr("somefunc", []Expr{}, noPos), noPos)),
	),
	newParseTest(
		"filter statement",
		"{% filter upper|escape %}Some text{% endfilter %}",
		mkModule(NewFilterNode([]string{"upper", "escape"}, NewBodyNode(noPos, NewTextNode("Some text", noPos)), noPos)),
	),
	newParseTest(
		"simple macro",
		"{% macro thing(var1, var2) %}Hello{% endmacro %}",
		mkModule(NewMacroNode("thing", []string{"var1", "var2"}, NewBodyNode(noPos, NewTextNode("Hello", noPos)), noPos)),
	),
	newParseTest(
		"simple macro2",
		"{% macro thing(var2) %}Hello{% endmacro %}",
		mkModule(NewMacroNode("thing", []string{"var2"}, NewBodyNode(noPos, NewTextNode("Hello", noPos)), noPos)),
	),
	newParseTest(
		"import statement",
		"{% import '::macros.html.twig' as mac %}",
		mkModule(NewImportNode(NewStringExpr("::macros.html.twig", noPos), "mac", noPos)),
	),
	newParseTest(
		"from statement",
		"{% from '::macros.html.twig' import input as field, textarea %}",
		mkModule(NewFromNode(NewStringExpr("::macros.html.twig", noPos), map[string]string{"input": "field", "textarea": "textarea"}, noPos)),
	),
	newParseTest(
		"ternary if expression",
		"{{ test ? 'Hello' : 'World' }}",
		mkModule(NewPrintNode(NewTernaryIfExpr(NewNameExpr("test", noPos), NewStringExpr("Hello", noPos), NewStringExpr("World", noPos), noPos), noPos)),
	),
	newParseTest(
		"for loop filter application (#3)",
		"{% for row in items|batch(3, 'No Item') %}{% endfor %}",
		mkModule(NewForNode("", "row", NewFilterExpr("batch", []Expr{NewNameExpr("items", noPos), NewNumberExpr("3", noPos), NewStringExpr("No Item", noPos)}, noPos), NewBodyNode(noPos), NewBodyNode(noPos), noPos)),
	),
	newParseTest(
		"hash literal",
		`{% set v = {"test": 1, "bar": 10,} %}`,
		mkModule(NewSetNode("v", NewHashExpr(noPos, NewKeyValueExpr(NewStringExpr("test", noPos), NewNumberExpr("1", noPos), noPos), NewKeyValueExpr(NewStringExpr("bar", noPos), NewNumberExpr("10", noPos), noPos)), noPos)),
	),
	newParseTest(
		"array literal",
		`{% set v = [1, "bar", 10,] %}`,
		mkModule(NewSetNode("v", NewArrayExpr(noPos, NewNumberExpr("1", noPos), NewStringExpr("bar", noPos), NewNumberExpr("10", noPos)), noPos)),
	),
	newParseTest(
		"property accesses in subexpression via dot",
		`{% if obj.prop == obj2.prop %}hi{% endif %}`,
		mkModule(NewIfNode(NewBinaryExpr(NewGetAttrExpr(NewNameExpr("obj", noPos), NewStringExpr("prop", noPos), nil, noPos), OpBinaryEqual, NewGetAttrExpr(NewNameExpr("obj2", noPos), NewStringExpr("prop", noPos), nil, noPos), noPos), NewBodyNode(noPos, NewTextNode("hi", noPos)), NewBodyNode(noPos), noPos)),
	),
	newParseTest(
		"property accesses in subexpression via array",
		`{% if obj.prop == obj2['prop'] %}hi{% endif %}`,
		mkModule(NewIfNode(NewBinaryExpr(NewGetAttrExpr(NewNameExpr("obj", noPos), NewStringExpr("prop", noPos), nil, noPos), OpBinaryEqual, NewGetAttrExpr(NewNameExpr("obj2", noPos), NewStringExpr("prop", noPos), nil, noPos), noPos), NewBodyNode(noPos, NewTextNode("hi", noPos)), NewBodyNode(noPos), noPos)),
	),
	newParseTest(
		"function call in subexpression",
		`{% if obj.prop == obj2('arg') %}hi{% endif %}`,
		mkModule(NewIfNode(NewBinaryExpr(NewGetAttrExpr(NewNameExpr("obj", noPos), NewStringExpr("prop", noPos), nil, noPos), OpBinaryEqual, NewFuncExpr("obj2", []Expr{NewStringExpr("arg", noPos)}, noPos), noPos), NewBodyNode(noPos, NewTextNode("hi", noPos)), NewBodyNode(noPos), noPos)),
	),
	newParseTest(
		"property access inside array access",
		`{{ prices[item.ID] }}`,
		mkModule(NewPrintNode(NewGetAttrExpr(NewNameExpr("prices", noPos), NewGetAttrExpr(NewNameExpr("item", noPos), NewStringExpr("ID", noPos), nil, noPos), nil, noPos), noPos)),
	),
	newParseTest(
		"filter application inside a binary expression",
		`{% if name|default(1) >= 0 %}{% endif %}`,
		mkModule(NewIfNode(NewBinaryExpr(NewFilterExpr("default", []Expr{NewNameExpr("name", noPos), NewNumberExpr("1", noPos)}, noPos), OpBinaryGreaterEqual, NewNumberExpr("0", noPos), noPos), NewBodyNode(noPos), NewBodyNode(noPos), noPos)),
	),
	newParseTest(
		"simple filter application inside a binary expression",
		`{% if name|keys > 0 %}{% endif %}`,
		mkModule(NewIfNode(NewBinaryExpr(NewFilterExpr("keys", []Expr{NewNameExpr("name", noPos)}, noPos), OpBinaryGreaterThan, NewNumberExpr("0", noPos), noPos), NewBodyNode(noPos), NewBodyNode(noPos), noPos)),
	),
	newParseTest(
		"property access inside array access",
		`{{ get_index(item.ID, prices)*item.Quantity }}`,
		mkModule(
			NewPrintNode(
				NewBinaryExpr(
					NewFuncExpr("get_index", []Expr{
						NewGetAttrExpr(NewNameExpr("item", noPos), NewStringExpr("ID", noPos), nil, noPos),
						NewNameExpr("prices", noPos)}, noPos),
					OpBinaryMultiply,
					NewGetAttrExpr(
						NewNameExpr("item", noPos),
						NewStringExpr("Quantity", noPos), nil, noPos), noPos), noPos)),
	),
	newParseTest(
		"verbatim tag",
		"{% verbatim %}{{as is}}{% endverbatim %}",
		mkModule(NewTextNode("{{as is}}", noPos)),
	),
	newParseTest(
		"is test and ternary",
		"{{ x is defined ? 1 : 0 }}",
		mkModule(
			NewPrintNode(
				NewTernaryIfExpr(
					NewBinaryExpr(
						NewNameExpr("x", noPos),
						OpBinaryIs,
						NewTestExpr("defined", nil, noPos), noPos),
					NewNumberExpr("1", noPos),
					NewNumberExpr("0", noPos), noPos), noPos))),
	newParseTest(
		"is not and ternary",
		"{{ x is not defined ? 1 : 0 }}",
		mkModule(
			NewPrintNode(
				NewTernaryIfExpr(
					NewBinaryExpr(
						NewNameExpr("x", noPos),
						OpBinaryIsNot,
						NewTestExpr("defined", nil, noPos), noPos),
					NewNumberExpr("1", noPos),
					NewNumberExpr("0", noPos), noPos), noPos))),
	newParseTest(
		"is not multi word test function and ternary",
		"{{ x is not equal to(5) ? 1 : 0 }}",
		mkModule(
			NewPrintNode(
				NewTernaryIfExpr(
					NewBinaryExpr(
						NewNameExpr("x", noPos),
						OpBinaryIsNot,
						NewTestExpr("equal to", []Expr{NewNumberExpr("5", noPos)}, noPos), noPos),
					NewNumberExpr("1", noPos),
					NewNumberExpr("0", noPos), noPos), noPos))),
	newParseTest(
		"unary not and ternary",
		"{{ not y ? 'a' : 'b' }}",
		mkModule(NewPrintNode(
			NewTernaryIfExpr(
				NewUnaryExpr(OpUnaryNot, NewNameExpr("y", noPos), noPos),
				NewStringExpr("a", noPos),
				NewStringExpr("b", noPos), noPos), noPos))),
	newParseTest(
		"unary and binary expression",
		`{{ not a and b }}{{ not "x#{y}" and b }}{{ -a ** b }}`,
		mkModule(
			NewPrintNode(
				NewBinaryExpr(
					NewUnaryExpr(OpUnaryNot, NewNameExpr("a", noPos), noPos),
					OpBinaryAnd,
					NewNameExpr("b", noPos), noPos), noPos),
			NewPrintNode(
				NewBinaryExpr(
					NewUnaryExpr(OpUnaryNot,
						NewBinaryExpr(NewStringExpr("x", noPos), OpBinaryConcat, NewNameExpr("y", noPos), noPos), noPos),
					OpBinaryAnd,
					NewNameExpr("b", noPos), noPos), noPos),
			NewPrintNode(
				NewUnaryExpr(OpUnaryNegative,
					NewBinaryExpr(NewNameExpr("a", noPos), OpBinaryPower, NewNameExpr("b", noPos), noPos), noPos), noPos))),
	newParseTest(
		"is test grouped ternary",
		"{{ (x is defined) ? 1 : 0 }}",
		mkModule(NewPrintNode(
			NewTernaryIfExpr(
				NewGroupExpr(
					NewBinaryExpr(
						NewNameExpr("x", noPos),
						OpBinaryIs,
						NewTestExpr("defined", nil, noPos), noPos), noPos),
				NewNumberExpr("1", noPos),
				NewNumberExpr("0", noPos), noPos), noPos))),
	newParseTest(
		"binary expression and ternary",
		"{{ 1 == 1 ? 'foo<br />' : '' }}",
		mkModule(NewPrintNode(
			NewTernaryIfExpr(
				NewBinaryExpr(
					NewNumberExpr("1", noPos),
					OpBinaryEqual,
					NewNumberExpr("1", noPos), noPos),
				NewStringExpr("foo<br />", noPos),
				NewStringExpr("", noPos), noPos), noPos))),
}

func nodeEqual(a, b Node) bool {
	if a.String() != b.String() {
		return false
	}

	return true
}

func evaluateTest(t *testing.T, test parseTest) {
	tree, err := Parse(test.input)
	if test.err != noError && err != nil && !strings.Contains(err.Error(), test.err) {
		t.Errorf("%s:\ngot error\n\t%+v\nexpected error\n\t%v", test.name, err, test.err)
		if e, ok := err.(DebugError); ok {
			t.Errorf("%s:\ntrace:\n%s", test.name, e.Debug())
		}
	} else if !nodeEqual(tree.root, test.expected) {
		t.Errorf("%s:\ngot\n\t%+v\nexpected\n\t%v", test.name, tree.root, test.expected)
		if err != nil {
			t.Errorf("%s:\ngot error\n\t%v", test.name, err.Error())
			if e, ok := err.(DebugError); ok {
				t.Errorf("%s: trace:\n%s", test.name, e.Debug())
			}
		}
	}
}

func TestParse(t *testing.T) {
	for _, test := range parseTests {
		evaluateTest(t, test)
	}
}
