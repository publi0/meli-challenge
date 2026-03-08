package model

import (
	"reflect"
	"testing"
)

func TestSpecsScan(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		src     any
		want    Specs
		wantErr bool
	}{
		{
			name: "nil source",
			src:  nil,
			want: Specs{},
		},
		{
			name: "empty string source",
			src:  "",
			want: Specs{},
		},
		{
			name: "json string source",
			src:  `{"memory":"8GB","color":"Black"}`,
			want: Specs{
				"memory": "8GB",
				"color":  "Black",
			},
		},
		{
			name: "json bytes source",
			src:  []byte(`{"brand":"Acme"}`),
			want: Specs{
				"brand": "Acme",
			},
		},
		{
			name:    "invalid json source",
			src:     `{"memory":`,
			wantErr: true,
		},
		{
			name:    "unsupported type source",
			src:     123,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var specs Specs
			err := specs.Scan(tt.src)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Scan() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Scan() unexpected error: %v", err)
			}

			if !reflect.DeepEqual(specs, tt.want) {
				t.Fatalf("Scan() = %#v, want %#v", specs, tt.want)
			}
		})
	}
}

func TestSpecsScanNilReceiver(t *testing.T) {
	t.Parallel()

	var specs *Specs
	if err := specs.Scan(`{"memory":"8GB"}`); err == nil {
		t.Fatalf("Scan() error = nil, want error for nil receiver")
	}
}
