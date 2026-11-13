// Package analytics menghitung indikator proses pengerjaan dari ActivityEvent.
// Semua angka dihitung di server supaya frontend tidak bisa mengarang metrik,
// dan semua hasil ditulis dengan bahasa netral (indikator, bukan tuduhan).
package analytics

import (
	"encoding/json"
	"math"
	"sort"

	"backend/internal/model"
)

const (
	// typingActiveGapMs adalah jeda maksimum antar event `type` yang masih
	// dihitung sebagai waktu aktif mengetik. Jeda lebih panjang dianggap siswa
	// berhenti, sehingga tidak menurunkan CPM secara tidak wajar.
	typingActiveGapMs = 5000

	// minimumActiveTypingMs dipakai saat hanya ada satu event `type` sehingga
	// tidak ada jeda yang bisa dijumlahkan.
	minimumActiveTypingMs = 1000

	// longPauseMs adalah jeda antar aktivitas yang dihitung sebagai jeda panjang.
	longPauseMs = 60000

	// tabLeaveBeforePasteWindowMs adalah rentang waktu sebelum `paste` untuk
	// menandai adanya keluar tab tepat sebelum menempel.
	tabLeaveBeforePasteWindowMs = 30000
)

// Metrics adalah angka indikator yang dikirim ke guru.
type Metrics struct {
	PasteRatio          float64 `json:"paste_ratio"`
	PasteCount          int     `json:"paste_count"`
	PasteChars          int     `json:"paste_chars"`
	TypingCPM           float64 `json:"typing_cpm"`
	DeleteRatio         float64 `json:"delete_ratio"`
	LongPauses          int     `json:"long_pauses"`
	TabLeaves           int     `json:"tab_leaves"`
	TabHiddenSeconds    float64 `json:"tab_hidden_seconds"`
	TabLeaveBeforePaste bool    `json:"tab_leave_before_paste"`
}

// Result adalah Metrics ditambah level dan alasan netral yang diturunkan dari
// ambang tugas.
type Result struct {
	Metrics
	Level       string `json:"level"`
	LevelReason string `json:"level_reason"`
}

// Input adalah bahan perhitungan: event satu pengerjaan dan jumlah karakter
// seluruh jawabannya.
type Input struct {
	Events      []model.ActivityEvent
	AnswerChars int
	PasteHigh   float64
	PasteMedium float64
}

// eventPayload adalah bagian payload yang dipakai perhitungan metrik.
type eventPayload struct {
	Text   *string `json:"text"`
	Length *int    `json:"length"`
}

// PayloadChars mengembalikan jumlah karakter yang dibawa satu payload. `length`
// diutamakan karena frontend sudah menghitungnya; kalau tidak ada, `text`
// dihitung sebagai cadangan. Dipakai juga oleh ringkasan proses (BE-23) untuk
// memilih butir evidence tanpa mengirim teks jawaban ke AI.
func PayloadChars(event model.ActivityEvent) int {
	return payloadChars(event)
}

// payloadChars adalah inti PayloadChars yang dipakai perhitungan metrik.
func payloadChars(event model.ActivityEvent) int {
	if len(event.Payload) == 0 {
		return 0
	}
	var payload eventPayload
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return 0
	}
	if payload.Length != nil && *payload.Length > 0 {
		return *payload.Length
	}
	if payload.Text != nil {
		return len([]rune(*payload.Text))
	}
	return 0
}

// Compute menghitung seluruh metrik lalu menentukan level dari rasio tempel.
// Event diurutkan berdasarkan seq lebih dulu karena seq adalah penentu urutan,
// bukan waktu dari browser.
func Compute(in Input) Result {
	events := make([]model.ActivityEvent, len(in.Events))
	copy(events, in.Events)
	sort.SliceStable(events, func(i, j int) bool { return events[i].Seq < events[j].Seq })

	// Offset keluar tab dikumpulkan dulu agar pengecekan "keluar tab sebelum
	// menempel" tidak menelusuri seluruh event untuk setiap paste.
	leaveOffsets := make([]int, 0, len(events))
	for _, event := range events {
		if event.Type == "tab_hidden" || event.Type == "blur" {
			leaveOffsets = append(leaveOffsets, event.ClientOffsetMs)
		}
	}

	var (
		pasteChars   int
		pasteCount   int
		typedChars   int
		deletedChars int
		tabLeaves    int
		longPauses   int

		activeTypingMs int64
		lastTypeOffset int
		hasTypeEvent   bool

		previousOffset    int
		hasPreviousOffset bool

		hiddenOpenAt    int
		hiddenIsOpen    bool
		tabHiddenMillis int64

		tabLeaveBeforePaste bool
	)

	for _, event := range events {
		switch event.Type {
		case "type":
			typedChars += payloadChars(event)
			if hasTypeEvent {
				gap := event.ClientOffsetMs - lastTypeOffset
				if gap > typingActiveGapMs {
					gap = typingActiveGapMs
				}
				if gap > 0 {
					activeTypingMs += int64(gap)
				}
			}
			lastTypeOffset = event.ClientOffsetMs
			hasTypeEvent = true

		case "delete":
			deletedChars += payloadChars(event)

		case "paste", "drop":
			pasteCount++
			pasteChars += payloadChars(event)
			for _, offset := range leaveOffsets {
				if offset <= event.ClientOffsetMs && event.ClientOffsetMs-offset <= tabLeaveBeforePasteWindowMs {
					tabLeaveBeforePaste = true
					break
				}
			}

		case "tab_hidden":
			tabLeaves++
			if !hiddenIsOpen {
				hiddenOpenAt = event.ClientOffsetMs
				hiddenIsOpen = true
			}

		case "blur":
			tabLeaves++

		case "tab_visible":
			// Durasi hanya dihitung untuk pasangan tab_hidden -> tab_visible
			// yang lengkap, supaya angka tidak menebak-nebak.
			if hiddenIsOpen {
				if event.ClientOffsetMs > hiddenOpenAt {
					tabHiddenMillis += int64(event.ClientOffsetMs - hiddenOpenAt)
				}
				hiddenIsOpen = false
			}
		}

		if hasPreviousOffset {
			if gap := event.ClientOffsetMs - previousOffset; gap > longPauseMs {
				longPauses++
			}
		}
		previousOffset = event.ClientOffsetMs
		hasPreviousOffset = true
	}

	if hasTypeEvent && activeTypingMs == 0 {
		activeTypingMs = minimumActiveTypingMs
	}

	metrics := Metrics{
		PasteCount:          pasteCount,
		PasteChars:          pasteChars,
		LongPauses:          longPauses,
		TabLeaves:           tabLeaves,
		TabHiddenSeconds:    round(float64(tabHiddenMillis)/1000, 2),
		TabLeaveBeforePaste: tabLeaveBeforePaste,
	}

	// paste_ratio disimpan sebagai pecahan 0..1 sesuai kontrak API; ambang
	// paste_high/paste_medium memakai skala persen sehingga dikalikan 100 saat
	// menentukan level.
	if in.AnswerChars > 0 {
		metrics.PasteRatio = round(math.Min(1, float64(pasteChars)/float64(in.AnswerChars)), 4)
	}
	if typedChars > 0 {
		metrics.TypingCPM = round(float64(typedChars)/(float64(activeTypingMs)/60000), 2)
	}
	if typedChars > 0 {
		metrics.DeleteRatio = round(float64(deletedChars)/float64(typedChars), 2)
	}

	level, reason := LevelFor(metrics.PasteRatio*100, in.PasteHigh, in.PasteMedium)
	return Result{Metrics: metrics, Level: level, LevelReason: reason}
}

// LevelFor menentukan level indikator dari rasio tempel dan ambang tugas.
// Persentase dipakai supaya selaras dengan kolom paste_high/paste_medium.
func LevelFor(pasteRatio, pasteHigh, pasteMedium float64) (level, reason string) {
	switch {
	case pasteRatio > pasteHigh:
		return "tinggi", "Sebagian besar teks jawaban ditempel."
	case pasteRatio > pasteMedium:
		return "sedang", "Sebagian teks jawaban ditempel dan sebagian diketik."
	default:
		return "rendah", "Sebagian besar teks jawaban diketik sendiri."
	}
}

// round membulatkan angka ke jumlah desimal tertentu.
func round(value float64, decimals int) float64 {
	factor := math.Pow(10, float64(decimals))
	return math.Round(value*factor) / factor
}
