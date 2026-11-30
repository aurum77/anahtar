package resp_test

import (
	"bufio"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/aurum77/anahtar/internal/handler"
	"github.com/aurum77/anahtar/internal/resp"
	"github.com/aurum77/anahtar/internal/resp/responseTypes"
)

// resp parse tests

func TestValidInput(t *testing.T) {
	expected := []string{"SET", "foo", "bar"}

	input := strings.NewReader("*3\r\n$3\r\nSET\r\n$3\r\nfoo\r\n$3\r\nbar\r\n")
	reader := bufio.NewReader(input)

	got := resp.Parse(reader)

	if got.Err != nil {
		t.Fatalf("Got error: %s", got.Err)
	}

	if !reflect.DeepEqual(got.Commands, expected) {
		t.Fatalf("Parse = %v; want [SET foo bar]", got.Commands)
	}
}

func TestInvalidInput(t *testing.T) {
	input := strings.NewReader("?3\r\n$3\r\nSET\r\n$3\r\nfoo\r\n$3\r\nbar\r\n")
	reader := bufio.NewReader(input)

	got := resp.Parse(reader)

	if got.Err == nil {
		t.Fatalf("Got no error on invalid input")
	}

	if !errors.Is(got.Err, resp.ErrInvalidCommandCountPrefix) {
		t.Fatalf("Got error: %s; want ErrInvalidCommandCountPrefix", got.Err)
	}
}

func TestTruncatedInput(t *testing.T) {
	input := strings.NewReader("*3\r\n$3\r\nSET\r\n$3\r\nfoo\r\n$5\r\nba")
	reader := bufio.NewReader(input)

	got := resp.Parse(reader)

	if got.Err == nil {
		t.Fatalf("Got no error on truncated input")
	}

	if !errors.Is(got.Err, resp.ErrIncompleteRESPRequest) {
		t.Fatalf("Got error: %s; want ErrIncompleteRESPRequest", got.Err)
	}
}

func TestInvalidDivider(t *testing.T) {
	input := strings.NewReader("*3\r\n$3\r\nSET\r\n$3\r\nfoo\r\n$3\r\nbar\n\r")
	reader := bufio.NewReader(input)

	got := resp.Parse(reader)

	if got.Err == nil {
		t.Fatalf("Got no error on invalid divider")
	}

	if !errors.Is(got.Err, resp.ErrInvalidRESPDivider) {
		t.Fatalf("Got error: %s; want ErrInvalidRESPDivider", got.Err)
	}
}

func TestCommandCountLimit(t *testing.T) {
	input := strings.NewReader("*129\r\n")
	reader := bufio.NewReader(input)

	got := resp.Parse(reader)

	if got.Err == nil {
		t.Fatalf("Got no error on command count")
	}

	if !errors.Is(got.Err, resp.ErrCommandCountCannotExceedLimit) {
		t.Fatalf("Got error: %s; want ErrCommandCountCannotExceedLimit", got.Err)
	}
}

func TestArgumentSizeLimit(t *testing.T) {
	input := strings.NewReader("*1\r\n$1048577\r\n")
	reader := bufio.NewReader(input)

	got := resp.Parse(reader)

	if got.Err == nil {
		t.Fatalf("Got no error on argument size")
	}

	if !errors.Is(got.Err, resp.ErrArgumentSizeCannotExceedSizeLimit) {
		t.Fatalf("Got error: %s; want ErrArgumentSizeCannotExceedSizeLimit", got.Err)
	}
}

func TestZeroCommandInput(t *testing.T) {
	input := strings.NewReader("*0\r\n")
	reader := bufio.NewReader(input)

	got := resp.Parse(reader)

	if got.Err == nil {
		t.Fatalf("Got no error on empty input")
	}

	if !errors.Is(got.Err, resp.ErrCommandCountCannotBeZero) {
		t.Fatalf("Got error: %s; want ErrCommandCountCannotBeZero", got.Err)
	}
}

func TestNegativeArgumentLength(t *testing.T) {
	input := strings.NewReader("*1\r\n$-1\r\n")
	reader := bufio.NewReader(input)

	got := resp.Parse(reader)

	if got.Err == nil {
		t.Fatalf("Got no error on negative argument length")
	}

	if !errors.Is(got.Err, resp.ErrArgumentLengthCannotBeNegative) {
		t.Fatalf("Got error: %s; want ErrArgumentLengthCannotBeNegative", got.Err)
	}
}

func TestZeroLengthArgument(t *testing.T) {
	expected := []string{""}

	input := strings.NewReader("*1\r\n$0\r\n\r\n")
	reader := bufio.NewReader(input)

	got := resp.Parse(reader)

	if got.Err != nil {
		t.Fatalf("Got error: %s", got.Err)
	}

	if !reflect.DeepEqual(got.Commands, expected) {
		t.Fatalf("Parse = %v; want [\"\"]", got.Commands)
	}
}

// resp conversion tests

func TestSimpleString(t *testing.T) {
	expected := "+OK\r\n"
	handlerResponse := handler.Response{Type: responseTypes.SimpleString, Message: "OK"}

	got := resp.ConvertResponse(handlerResponse)

	if got != expected {
		t.Fatalf("got %v; expected %s", got, expected)
	}
}

func TestBulkString(t *testing.T) {
	expected := "$3\r\nfoo\r\n"
	handlerResponse := handler.Response{Type: responseTypes.BulkString, Message: "foo"}

	got := resp.ConvertResponse(handlerResponse)

	if got != expected {
		t.Fatalf("got %v; expected %s", got, expected)
	}
}

func TestInteger(t *testing.T) {
	expected := ":1337\r\n"
	handlerResponse := handler.Response{Type: responseTypes.Integer, Message: "1337"}

	got := resp.ConvertResponse(handlerResponse)

	if got != expected {
		t.Fatalf("got %v; expected %s", got, expected)
	}
}

func TestEmptyBulkString(t *testing.T) {
	expected := "$0\r\n\r\n"
	handlerResponse := handler.Response{Type: responseTypes.BulkString, Message: ""}

	got := resp.ConvertResponse(handlerResponse)

	if got != expected {
		t.Fatalf("got %v; expected %s", got, expected)
	}
}

func TestNull(t *testing.T) {
	expected := "$-1\r\n"
	handlerResponse := handler.Response{Type: responseTypes.Null, Message: ""}

	got := resp.ConvertResponse(handlerResponse)

	if got != expected {
		t.Fatalf("got %v; expected %s", got, expected)
	}
}

func TestUnicode(t *testing.T) {
	//
	expected := "$5\r\nTürk\r\n"
	handlerResponse := handler.Response{Type: responseTypes.BulkString, Message: "Türk"}

	got := resp.ConvertResponse(handlerResponse)

	if got != expected {
		t.Fatalf("got %v; expected %s", got, expected)
	}
}

func TestError(t *testing.T) {
	expected := "-ERR something went wrong\r\n"
	handlerResponse := handler.Response{Type: responseTypes.Error, Message: "ERR something went wrong"}

	got := resp.ConvertResponse(handlerResponse)

	if got != expected {
		t.Fatalf("got %v; expected %s", got, expected)
	}
}
