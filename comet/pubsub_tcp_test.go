// Copyright © 2014 Terry Mao, LiuDing All rights reserved.
// This file is part of gopush-cluster.

// gopush-cluster is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.

// gopush-cluster is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.

// You should have received a copy of the GNU General Public License
// along with gopush-cluster.  If not, see <http://www.gnu.org/licenses/>.

package main

import (
	"bufio"
	"reflect"
	"strings"
	"testing"
)

func TestParseCmdSize(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		prefix  uint8
		want    int
		wantErr error
	}{
		{name: "valid size", input: "$3\r\n", prefix: '$', want: 3},
		{name: "zero size", input: "$0\r\n", prefix: '$', want: 0},
		{name: "negative size", input: "$-1\r\n", prefix: '$', wantErr: ErrProtocol},
		{name: "size over limit", input: "$1048577\r\n", prefix: '$', wantErr: ErrProtocol},
		{name: "invalid prefix", input: "*3\r\n", prefix: '$', wantErr: ErrProtocol},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCmdSize(bufio.NewReader(strings.NewReader(tt.input)), tt.prefix)
			if err != tt.wantErr {
				t.Fatalf("parseCmdSize() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("parseCmdSize() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestParseCmd(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []string
		wantErr error
	}{
		{
			name:    "negative bulk length does not panic",
			input:   "*1\r\n$-1\r\n\n",
			wantErr: ErrProtocol,
		},
		{
			name:  "valid command",
			input: "*1\r\n$3\r\nsub\r\n",
			want:  []string{"sub"},
		},
		{
			name:    "negative bulk length with mismatched data",
			input:   "*1\r\n$-2\r\nabc\r\n",
			wantErr: ErrProtocol,
		},
		{
			name:    "declared length exceeds data",
			input:   "*1\r\n$4\r\nsub\r\n",
			wantErr: ErrProtocol,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCmd(bufio.NewReader(strings.NewReader(tt.input)))
			if err != tt.wantErr {
				t.Fatalf("parseCmd() error = %v, want %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("parseCmd() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseCmdData(t *testing.T) {
	tests := []struct {
		name    string
		cmdLen  int
		input   string
		want    []byte
		wantErr error
	}{
		{
			name:    "negative length with empty line",
			cmdLen:  -1,
			input:   "\n",
			wantErr: ErrProtocol,
		},
		{
			name:    "negative length with mismatched data",
			cmdLen:  -2,
			input:   "abc\r\n",
			wantErr: ErrProtocol,
		},
		{
			name:    "declared length exceeds data",
			cmdLen:  4,
			input:   "sub\r\n",
			wantErr: ErrProtocol,
		},
		{
			name:   "valid data",
			cmdLen: 3,
			input:  "sub\r\n",
			want:   []byte("sub"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCmdData(bufio.NewReader(strings.NewReader(tt.input)), tt.cmdLen)
			if err != tt.wantErr {
				t.Fatalf("parseCmdData() error = %v, want %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("parseCmdData() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
