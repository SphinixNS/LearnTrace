package importer_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"backend/internal/importer"
)

func TestParseUserCSV_HandlesBOMQuotesAndCRLF(t *testing.T) {
	input := "\ufeffname,email,role,class,subject\r\n" +
		"\"Budi, S.Pd\",Budi@Example.com,teacher,,\"Matematika\"\r\n" +
		"Ani,ani@example.com,student,\"Kelas 7A\",\r\n"

	rows, err := importer.ParseUserCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseUserCSV gagal: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("jumlah baris = %d, ingin 2", len(rows))
	}
	if rows[0].Name != "Budi, S.Pd" {
		t.Errorf("nama baris 1 = %q, ingin %q", rows[0].Name, "Budi, S.Pd")
	}
	if rows[0].Email != "Budi@Example.com" {
		t.Errorf("email baris 1 = %q", rows[0].Email)
	}
	if rows[0].Subject != "Matematika" {
		t.Errorf("subject baris 1 = %q", rows[0].Subject)
	}
	if rows[1].Class != "Kelas 7A" {
		t.Errorf("class baris 2 = %q", rows[1].Class)
	}
	if rows[0].Row != 2 || rows[1].Row != 3 {
		t.Errorf("nomor baris = %d,%d, ingin 2,3", rows[0].Row, rows[1].Row)
	}
}

func TestParseUserCSV_AcceptsReorderedHeader(t *testing.T) {
	input := "email,name,role,class,subject\nani@example.com,Ani,student,Kelas 7A,\n"

	rows, err := importer.ParseUserCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseUserCSV gagal: %v", err)
	}
	if len(rows) != 1 || rows[0].Name != "Ani" || rows[0].Email != "ani@example.com" {
		t.Fatalf("hasil parsing tidak sesuai: %+v", rows)
	}
}

func TestParseUserCSV_FileLevelErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  error
	}{
		{name: "kosong", input: "", want: importer.ErrFileEmpty},
		{name: "hanya header", input: "name,email,role,class,subject\n", want: importer.ErrFileEmpty},
		{name: "header kurang", input: "name,email,role,class\nAni,ani@example.com,student,7A\n", want: importer.ErrHeaderInvalid},
		{name: "header asing", input: "nama,email,role,class,subject\nAni,ani@example.com,student,7A,\n", want: importer.ErrHeaderInvalid},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := importer.ParseUserCSV(strings.NewReader(test.input))
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, ingin %v", err, test.want)
			}
		})
	}
}

func TestParseUserCSV_TooManyRows(t *testing.T) {
	var builder strings.Builder
	builder.WriteString("name,email,role,class,subject\n")
	for i := 0; i <= importer.MaxRows; i++ {
		fmt.Fprintf(&builder, "Siswa %d,siswa%d@example.com,student,Kelas 7A,\n", i, i)
	}

	_, err := importer.ParseUserCSV(strings.NewReader(builder.String()))
	if !errors.Is(err, importer.ErrTooManyRows) {
		t.Fatalf("error = %v, ingin %v", err, importer.ErrTooManyRows)
	}
}

func TestParseMembershipCSV(t *testing.T) {
	input := "\ufeffemail\r\nani@example.com\r\nbudi@example.com\r\n"

	rows, err := importer.ParseMembershipCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseMembershipCSV gagal: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("jumlah baris = %d, ingin 2", len(rows))
	}
	if rows[0].Email != "ani@example.com" || rows[0].Row != 2 {
		t.Fatalf("baris 1 tidak sesuai: %+v", rows[0])
	}
}

func TestParseMembershipCSV_InvalidHeader(t *testing.T) {
	_, err := importer.ParseMembershipCSV(strings.NewReader("name\nAni\n"))
	if !errors.Is(err, importer.ErrHeaderInvalid) {
		t.Fatalf("error = %v, ingin %v", err, importer.ErrHeaderInvalid)
	}
}
