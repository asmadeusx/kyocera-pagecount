package snmp

import (
	"testing"

	"github.com/gosnmp/gosnmp"
)

func TestExtractCounter(t *testing.T) {
	tests := []struct {
		name    string
		pdu     gosnmp.SnmpPDU
		want    int
		wantErr bool
	}{
		{
			name:    "uint (gosnmp v1.47+ Counter32/64)",
			pdu:     gosnmp.SnmpPDU{Type: gosnmp.Counter32, Value: uint(12543)},
			want:    12543,
			wantErr: false,
		},
		{
			name:    "uint32 (старый API)",
			pdu:     gosnmp.SnmpPDU{Type: gosnmp.Counter32, Value: uint32(9999)},
			want:    9999,
			wantErr: false,
		},
		{
			name:    "uint64",
			pdu:     gosnmp.SnmpPDU{Type: gosnmp.Counter64, Value: uint64(123456789)},
			want:    123456789,
			wantErr: false,
		},
		{
			name:    "int",
			pdu:     gosnmp.SnmpPDU{Type: gosnmp.Integer, Value: int(42)},
			want:    42,
			wantErr: false,
		},
		{
			name:    "неизвестный тип",
			pdu:     gosnmp.SnmpPDU{Type: gosnmp.OctetString, Value: "oops"},
			want:    0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := extractCounter(tt.pdu)
			if (err != nil) != tt.wantErr {
				t.Errorf("extractCounter() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("extractCounter() = %v, want %v", got, tt.want)
			}
		})
	}
}
