package main

import (
	"fmt"
	"strings"

	"honnef.co/go/tools/analysis/report"
)

type TokenType int

const (
	// Single-char tokens
	TOKEN_TYPE_LEFT_PAREN TokenType = iota
	TOKEN_TYPE_RIGHT_PAREN
	TOKEN_TYPE_LEFT_BRACE
	TOKEN_TYPE_RIGHT_BRACE
	TOKEN_TYPE_COMMA
	TOKEN_TYPE_DOT
	TOKEN_TYPE_MINUS
	TOKEN_TYPE_PLUS
	TOKEN_TYPE_SEMICOLON
	TOKEN_TYPE_SLASH
	TOKEN_TYPE_STAR

	// 1-2 character tokens

	TOKEN_TYPE_EQUAL
	TOKEN_TYPE_EQUAL_EQUAL
	TOKEN_TYPE_BANG
	TOKEN_TYPE_BANG_EQUAL
	TOKEN_TYPE_GREATER
	TOKEN_TYPE_GREATER_EQUAL
	TOKEN_TYPE_LESS
	TOKEN_TYPE_LESS_EQUAL

	// literals
	TOKEN_TYPE_IDENTIFIER
	TOKEN_TYPE_STRING
	TOKEN_TYPE_NUMBER

	// keywords
	TOKEN_TYPE_AND
	TOKEN_TYPE_CLASS
	TOKEN_TYPE_ELSE
	TOKEN_TYPE_FALSE
	TOKEN_TYPE_FUN
	TOKEN_TYPE_FOR
	TOKEN_TYPE_IF
	TOKEN_TYPE_NIL
	TOKEN_TYPE_OR
	TOKEN_TYPE_PRINT
	TOKEN_TYPE_RETURN
	TOKEN_TYPE_SUPER
	TOKEN_TYPE_THIS
	TOKEN_TYPE_TRUE
	TOKEN_TYPE_VAR
	TOKEN_TYPE_WHILE
	TOKEN_TYPE_EOF
)

var ttype_to_string = map[TokenType]string{
	TOKEN_TYPE_LEFT_PAREN:    "LEFT_PAREN",
	TOKEN_TYPE_RIGHT_PAREN:   "RIGHT_PAREN",
	TOKEN_TYPE_LEFT_BRACE:    "LEFT_BRACE",
	TOKEN_TYPE_RIGHT_BRACE:   "RIGHT_BRACE",
	TOKEN_TYPE_COMMA:         "COMMA",
	TOKEN_TYPE_DOT:           "DOT",
	TOKEN_TYPE_MINUS:         "MINUS",
	TOKEN_TYPE_PLUS:          "PLUS",
	TOKEN_TYPE_SEMICOLON:     "SEMICOLON",
	TOKEN_TYPE_SLASH:         "SLASH",
	TOKEN_TYPE_STAR:          "STAR",
	TOKEN_TYPE_EQUAL:         "EQUAL",
	TOKEN_TYPE_EQUAL_EQUAL:   "EQUAL_EQUAL",
	TOKEN_TYPE_BANG:          "BANG",
	TOKEN_TYPE_BANG_EQUAL:    "BANG_EQUAL",
	TOKEN_TYPE_GREATER:       "GREATER",
	TOKEN_TYPE_GREATER_EQUAL: "GREATER_EQUAL",
	TOKEN_TYPE_LESS:          "LESS",
	TOKEN_TYPE_LESS_EQUAL:    "LESS_EQUAL",
	TOKEN_TYPE_IDENTIFIER:    "IDENTIFIER",
	TOKEN_TYPE_STRING:        "STRING",
	TOKEN_TYPE_NUMBER:        "NUMBER",
	TOKEN_TYPE_AND:           "AND",
	TOKEN_TYPE_CLASS:         "CLASS",
	TOKEN_TYPE_ELSE:          "ELSE",
	TOKEN_TYPE_FALSE:         "FALSE",
	TOKEN_TYPE_FUN:           "FUN",
	TOKEN_TYPE_FOR:           "FOR",
	TOKEN_TYPE_IF:            "IF",
	TOKEN_TYPE_NIL:           "NIL",
	TOKEN_TYPE_OR:            "OR",
	TOKEN_TYPE_PRINT:         "PRINT",
	TOKEN_TYPE_RETURN:        "RETURN",
	TOKEN_TYPE_SUPER:         "SUPER",
	TOKEN_TYPE_THIS:          "THIS",
	TOKEN_TYPE_TRUE:          "TRUE",
	TOKEN_TYPE_VAR:           "VAR",
	TOKEN_TYPE_WHILE:         "WHILE",
	TOKEN_TYPE_EOF:           "EOF",
}

type Token struct {
	ttype   TokenType
	lexeme  string
	literal string
	line    int
}

func (tok Token) String() string {
	return fmt.Sprintf("%s %s %s", ttype_to_string[tok.ttype], tok.lexeme, tok.literal)
}

type Scanner struct {
	source  string
	tokens  []Token
	start   int
	current int
	line    int
}

func (s *Scanner) addToken(ttype TokenType) {
	s.addTokenLiteral(ttype, "")
}

func (s *Scanner) addTokenLiteral(ttype TokenType, literal string) {
	text := s.source[s.start:s.current]
	s.tokens = append(s.tokens, Token{
		ttype:   ttype,
		lexeme:  text,
		literal: literal,
		line:    s.line,
	})
}

func (s *Scanner) isAtEnd() bool {
	return s.current >= len(s.source)
}

func (s *Scanner) advance() byte {
	res := s.source[s.current]
	s.current += 1
	return res
}

func (s *Scanner) peek() byte {
	if s.isAtEnd() {
		// return '\000'
		return '\x00'
	}

	return s.source[s.current]
}

func (s *Scanner) match(expected byte) bool {
	if s.isAtEnd() {
		return false
	}

	if s.source[s.current] != expected {
		return false
	}

	s.current += 1
	return true
}

func (s *Scanner) string() {
	for s.peek() != '"' && !s.isAtEnd() {
		if s.peek() == '\n' {
			s.line += 1
		}
		s.advance()
	}

	if s.isAtEnd() {
		interpreter_error(s.line, "", "Unterminated string")
		return
	}

	s.advance()

	value := s.source[s.start+1 : s.current-1]
	s.addTokenLiteral(TOKEN_TYPE_STRING, value)
}

func (s *Scanner) scanToken() {
	c := s.advance()
	switch c {
	case '(':
		s.addToken(TOKEN_TYPE_LEFT_PAREN)
	case ')':
		s.addToken(TOKEN_TYPE_RIGHT_PAREN)
	case '{':
		s.addToken(TOKEN_TYPE_LEFT_BRACE)
	case '}':
		s.addToken(TOKEN_TYPE_RIGHT_BRACE)
	case ',':
		s.addToken(TOKEN_TYPE_COMMA)
	case '-':
		s.addToken(TOKEN_TYPE_MINUS)
	case '+':
		s.addToken(TOKEN_TYPE_PLUS)
	case ';':
		s.addToken(TOKEN_TYPE_SEMICOLON)
	case '*':
		s.addToken(TOKEN_TYPE_STAR)
	case '!':
		if s.match('=') {
			s.addToken(TOKEN_TYPE_BANG_EQUAL)
		} else {
			s.addToken(TOKEN_TYPE_BANG)
		}
	case '=':
		if s.match('=') {
			s.addToken(TOKEN_TYPE_EQUAL_EQUAL)
		} else {
			s.addToken(TOKEN_TYPE_EQUAL)
		}
	case '<':
		if s.match('=') {
			s.addToken(TOKEN_TYPE_LESS_EQUAL)
		} else {
			s.addToken(TOKEN_TYPE_LESS)
		}
	case '>':
		if s.match('=') {
			s.addToken(TOKEN_TYPE_GREATER_EQUAL)
		} else {
			s.addToken(TOKEN_TYPE_GREATER)
		}
	case '/':
		if s.match('/') {
			for s.peek() != '\n' && !s.isAtEnd() {
				fmt.Println("AAAAA")
				s.advance()
			}
		} else {
			s.addToken(TOKEN_TYPE_SLASH)
		}
	case '"':
		s.string()
	case ' ':
		fallthrough
	case '\t':
		fallthrough
	case '\r':
		break
	case '\n':
		s.line += 1
	default:
		interpreter_error(s.line, "", "Unexpected character: "+string(c))
	}
}

func (s *Scanner) scanTokens() {
	for !s.isAtEnd() {
		s.start = s.current
		s.scanToken()
	}
}
