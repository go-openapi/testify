// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package doctree

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// RepeatedKeys tells [FromJSON] how to read a key repeated in a JSON object.
type RepeatedKeys uint8

const (
	// KeepAll keeps an entry for every occurrence of the key.
	KeepAll RepeatedKeys = iota
	// KeepLast keeps a single entry with the last value, as [json.Unmarshal] does. It stays where the key first appears.
	KeepLast
	// Reject returns an error that wraps [ErrRepeatedKey].
	Reject
)

// ErrRepeatedKey is returned by [FromJSON] with [Reject], when an object holds the same key twice.
var ErrRepeatedKey = errors.New("repeated key")

// FromJSON parses a JSON document.
//
// It returns an error for an empty or truncated document, and for data after the first value.
func FromJSON(data []byte, repeated RepeatedKeys) (Node, error) {
	// Check the whole document first, since json.Decoder accepts trailing data and has no limit on nesting.
	var raw json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return Node{}, err
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // float64 would lose digits
	p := jsonParser{data: data, decoder: decoder, line: 1, repeated: repeated}

	return p.value()
}

type jsonParser struct {
	data     []byte
	decoder  *json.Decoder
	offset   int
	line     int
	repeated RepeatedKeys
}

// token returns the next token and its line.
func (p *jsonParser) token() (json.Token, int, error) {
	token, err := p.decoder.Token()
	if err != nil {
		return nil, 0, fmt.Errorf("reading JSON token: %w", err)
	}

	// A JSON token holds no line feed, so it ends on the line where it starts.
	end := int(p.decoder.InputOffset())
	p.line += bytes.Count(p.data[p.offset:end], []byte{'\n'})
	p.offset = end

	return token, p.line, nil
}

func (p *jsonParser) value() (Node, error) {
	token, line, err := p.token()
	if err != nil {
		return Node{}, err
	}

	switch t := token.(type) {
	case json.Delim:
		if t == '[' {
			return p.array(line)
		}

		return p.object(line)
	case string:
		return Node{Tag: TagString, Value: t, Line: line}, nil
	case json.Number:
		return Node{Tag: "number", Value: CanonicalNumber(t.String()), Text: t.String(), Line: line}, nil
	case bool:
		return Node{Tag: "bool", Value: strconv.FormatBool(t), Line: line}, nil
	default:
		return Node{Tag: "null", Value: "null", Line: line}, nil
	}
}

func (p *jsonParser) array(line int) (Node, error) {
	n := Node{Kind: Sequence, Line: line}

	for p.decoder.More() {
		item, err := p.value()
		if err != nil {
			return Node{}, err
		}
		n.Items = append(n.Items, item)
	}

	_, _, err := p.token() // the closing bracket

	return n, err
}

func (p *jsonParser) object(line int) (Node, error) {
	n := Node{Kind: Mapping, Line: line}
	positions := make(map[string]int) // the index of each key in n.Entries

	for p.decoder.More() {
		key, err := p.value()
		if err != nil {
			return Node{}, err
		}

		value, err := p.value()
		if err != nil {
			return Node{}, err
		}

		position, found := positions[key.Value]
		switch {
		case found && p.repeated == Reject:
			return Node{}, fmt.Errorf("line %d: %w %q", key.Line, ErrRepeatedKey, key.Value)
		case found && p.repeated == KeepLast:
			n.Entries[position].Value = value
		default:
			positions[key.Value] = len(n.Entries)
			n.Entries = append(n.Entries, Entry{Key: key, Value: value})
		}
	}

	_, _, err := p.token() // the closing brace

	return n, err
}

// CanonicalNumber returns the same text for all the spellings of a JSON number, such as "1", "1.0" and "10e-1".
//
// The result holds the digits without leading and trailing zeros, then a power of ten: "-12.50" becomes "-125e-1".
// Zero is always "0", so "-0" equals "0" as it does with [json.Unmarshal].
//
// The number is never expanded: "1e1000000000" would take 1 GB with a big.Int.
func CanonicalNumber(text string) string {
	mantissa, exponentText, _ := strings.Cut(strings.ToLower(text), "e")
	digits, negative := strings.CutPrefix(mantissa, "-")
	integer, fraction, _ := strings.Cut(digits, ".")

	digits = strings.TrimLeft(integer+fraction, "0")
	if digits == "" {
		return "0"
	}

	significant := strings.TrimRight(digits, "0")
	exponent := shiftExponent(exponentText, int64(len(digits)-len(significant)-len(fraction)))

	sign := ""
	if negative {
		sign = "-"
	}

	return sign + significant + "e" + exponent
}

// shiftExponent adds shift to an exponent of any length, and returns the sum without leading zeros.
//
// It only computes on the last digits, then carries 1 over the others.
// A big.Int would convert the whole text to binary and back, which takes seconds for 1 MB of digits.
func shiftExponent(text string, shift int64) string {
	const (
		tailSize = 18 // an int64 holds any sum of two numbers of 18 digits
		tailUnit = 1_000_000_000_000_000_000
	)

	digits, negative := strings.CutPrefix(text, "-")
	digits = strings.TrimLeft(digits, "+0")

	if len(digits) <= tailSize {
		exponent, _ := strconv.ParseInt("0"+digits, 10, 64)
		if negative {
			exponent = -exponent
		}

		return strconv.FormatInt(exponent+shift, 10)
	}

	sign := ""
	if negative {
		sign = "-"
		shift = -shift
	}

	// The shift is at most the length of a document, so the head changes by 1 at most and the sign never does.
	head := []byte(digits[:len(digits)-tailSize])
	tail, _ := strconv.ParseInt(digits[len(digits)-tailSize:], 10, 64)
	tail += shift

	switch {
	case tail < 0:
		tail += tailUnit
		carryDown(head)
	case tail >= tailUnit:
		tail -= tailUnit
		if carryUp(head) {
			head = append([]byte{'1'}, head...)
		}
	}

	sum := strings.TrimLeft(string(head)+fmt.Sprintf("%0*d", tailSize, tail), "0")

	return sign + sum
}

// carryUp adds 1 to a decimal number. It returns true when all the digits were 9, and are now 0.
func carryUp(digits []byte) bool {
	for i := len(digits) - 1; i >= 0; i-- {
		if digits[i] != '9' {
			digits[i]++

			return false
		}
		digits[i] = '0'
	}

	return true
}

// carryDown subtracts 1 from a decimal number, which must not be zero.
func carryDown(digits []byte) {
	for i := len(digits) - 1; i >= 0; i-- {
		if digits[i] != '0' {
			digits[i]--

			return
		}
		digits[i] = '9'
	}
}
