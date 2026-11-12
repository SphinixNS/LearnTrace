// Package importer mengurai berkas CSV untuk impor akun dan keanggotaan
// kelas (BE-21). Semua aturan tingkat berkas (ukuran, BOM, header, jumlah
// baris) ditangani di sini supaya service tinggal memproses barisnya.
package importer

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"strings"
)

const (
	// MaxRows adalah jumlah maksimal baris data (tanpa header) per berkas.
	MaxRows = 500
	// MaxFileSize adalah ukuran maksimal berkas CSV yang diterima (2 MB).
	MaxFileSize = 2 * 1024 * 1024
)

var (
	ErrFileEmpty     = errors.New("berkas kosong atau hanya berisi header")
	ErrHeaderInvalid = errors.New("header kolom CSV tidak cocok")
	ErrTooManyRows   = errors.New("jumlah baris data melebihi batas")
	ErrFileTooLarge  = errors.New("ukuran berkas melebihi batas")
	ErrFileInvalid   = errors.New("berkas CSV tidak dapat dibaca")
)

// UserRow adalah satu baris CSV impor akun.
type UserRow struct {
	Row     int // nomor baris di berkas (header = 1)
	Name    string
	Email   string
	Role    string
	Class   string
	Subject string
}

// MembershipRow adalah satu baris CSV impor keanggotaan kelas.
type MembershipRow struct {
	Row   int
	Email string
}

var userColumns = []string{"name", "email", "role", "class", "subject"}

// ParseUserCSV membaca berkas impor akun dengan header
// name,email,role,class,subject. Urutan kolom boleh berbeda selama kelima
// nama kolom ada tepat satu kali.
func ParseUserCSV(reader io.Reader) ([]UserRow, error) {
	records, err := readRecords(reader)
	if err != nil {
		return nil, err
	}

	index, err := columnIndex(records[0], userColumns)
	if err != nil {
		return nil, err
	}

	rows := make([]UserRow, 0, len(records)-1)
	for i := 1; i < len(records); i++ {
		record := records[i]
		if isBlankRecord(record) {
			continue
		}
		rows = append(rows, UserRow{
			Row:     i + 1,
			Name:    field(record, index["name"]),
			Email:   field(record, index["email"]),
			Role:    field(record, index["role"]),
			Class:   field(record, index["class"]),
			Subject: field(record, index["subject"]),
		})
	}

	return finishRows(rows)
}

// ParseMembershipCSV membaca berkas impor keanggotaan kelas dengan satu
// kolom header: email.
func ParseMembershipCSV(reader io.Reader) ([]MembershipRow, error) {
	records, err := readRecords(reader)
	if err != nil {
		return nil, err
	}

	index, err := columnIndex(records[0], []string{"email"})
	if err != nil {
		return nil, err
	}

	rows := make([]MembershipRow, 0, len(records)-1)
	for i := 1; i < len(records); i++ {
		record := records[i]
		if isBlankRecord(record) {
			continue
		}
		rows = append(rows, MembershipRow{
			Row:   i + 1,
			Email: field(record, index["email"]),
		})
	}

	return finishRows(rows)
}

func readRecords(reader io.Reader) ([][]string, error) {
	data, err := io.ReadAll(io.LimitReader(reader, MaxFileSize+1))
	if err != nil {
		return nil, ErrFileInvalid
	}
	if len(data) > MaxFileSize {
		return nil, ErrFileTooLarge
	}

	// Excel sering menyimpan UTF-8 dengan BOM di awal berkas.
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, ErrFileEmpty
	}

	csvReader := csv.NewReader(bytes.NewReader(data))
	csvReader.FieldsPerRecord = -1
	csvReader.LazyQuotes = true
	csvReader.TrimLeadingSpace = true

	records, err := csvReader.ReadAll()
	if err != nil {
		return nil, ErrFileInvalid
	}
	if len(records) == 0 {
		return nil, ErrFileEmpty
	}
	return records, nil
}

func columnIndex(header []string, required []string) (map[string]int, error) {
	if len(header) != len(required) {
		return nil, ErrHeaderInvalid
	}

	index := make(map[string]int, len(header))
	for position, column := range header {
		name := normalize(column)
		if name == "" {
			return nil, ErrHeaderInvalid
		}
		if _, exists := index[name]; exists {
			return nil, ErrHeaderInvalid
		}
		index[name] = position
	}

	for _, name := range required {
		if _, exists := index[name]; !exists {
			return nil, ErrHeaderInvalid
		}
	}
	return index, nil
}

func finishRows[T any](rows []T) ([]T, error) {
	if len(rows) == 0 {
		return nil, ErrFileEmpty
	}
	if len(rows) > MaxRows {
		return nil, ErrTooManyRows
	}
	return rows, nil
}

func isBlankRecord(record []string) bool {
	for _, value := range record {
		if strings.TrimSpace(value) != "" {
			return false
		}
	}
	return true
}

func field(record []string, index int) string {
	if index < 0 || index >= len(record) {
		return ""
	}
	return strings.TrimSpace(record[index])
}

func normalize(value string) string {
	value = strings.TrimPrefix(value, "\ufeff")
	return strings.ToLower(strings.TrimSpace(value))
}
