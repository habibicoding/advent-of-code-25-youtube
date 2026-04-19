package util

import "testing"

func TestReadInput(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		want    string
		wantErr bool
	}{
		{
			name:    "reading data was successful",
			path:    "testdata/sample.txt",
			want:    "L68\nL30\nR48\nL5\nR60\nL55\nL1\nL99\nR14\nL82",
			wantErr: false,
		},
		{
			name:    "reading data failed",
			path:    "testdata/file-non-existing.txt",
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ReadInput(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("ReadInput() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ReadInput() = %v, want %v", got, tt.want)
			}
		})
	}
}
