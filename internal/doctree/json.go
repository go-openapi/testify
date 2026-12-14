// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package doctree

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// FromJSON parses a JSON document.
//
// It returns an error for an empty or truncated document, and for data after the first value.
//
// A repeated key is kept as many times as the document holds it, whereas [json.Unmarshal] keeps the last value only.
func FromJSON(data []byte) (Node, error) {
	// Check the whole document first, since json.Decoder accepts trailing data and has no limit on nesting.
	var raw json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return Node{}, err
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // float64 would lose digits
	p := jsonParser{data: data, decoder: decoder, line: 1}

	return p.value()
}

type jsonParser struct {
	data    []byte
	decoder *json.Decoder
	offset  int
	line    int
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
		return Node{Tag: "number", Value: canonicalNumber(t.String()), Text: t.String(), Line: line}, nil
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

	for p.decoder.More() {
		key, err := p.value()
		if err != nil {
			return Node{}, err
		}

		value, err := p.value()
		if err != nil {
			return Node{}, err
		}
		n.Entries = append(n.Entries, Entry{Key: key, Value: value})
	}

	_, _, err := p.token() // the closing brace

	return n, err
}

// canonicalNumber returns the same text for all the spellings of a JSON number, such as "1", "1.0" and "10e-1".
//
// The result holds the digits without leading and trailing zeros, then a power of ten: "-12.50" becomes "-125e-1".
// Zero is always "0", so "-0" equals "0" as it does with [json.Unmarshal].
//
// The number is never expanded: "1e1000000000" would take 1 GB with a big.Int.
func canonicalNumber(text string) string {
	const decimal = 10

	mantissa, exponentText, _ := strings.Cut(strings.ToLower(text), "e")
	digits, negative := strings.CutPrefix(mantissa, "-")
	integer, fraction, _ := strings.Cut(digits, ".")

	digits = strings.TrimLeft(integer+fraction, "0")
	if digits == "" {
		return "0"
	}

	// The exponent itself may exceed an int64.
	exponent := new(big.Int)
	if exponentText != "" {
		exponent.SetString(exponentText, decimal)
	}

	significant := strings.TrimRight(digits, "0")
	exponent.Add(exponent, big.NewInt(int64(len(digits)-len(significant)-len(fraction))))

	sign := ""
	if negative {
		sign = "-"
	}

	return sign + significant + "e" + exponent.String()
}
