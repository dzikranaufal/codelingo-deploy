package content

import (
	"math/rand/v2"
	"regexp"
	"strings"

	"codelingo/backend/internal/models"
)

// SlotMarker = penanda slot kosong pada kode soal drag-and-drop.
const SlotMarker = "{{}}"

var blankLine = regexp.MustCompile(`\n[ \t]*\n`)

// SplitCode memisahkan teks soal menjadi kalimat soal dan blok kode, agar kode
// tampil di kotak kode sendiri (monospace, indentasi terjaga) dan bukan menyatu
// dengan teks soal. Dua format didukung:
//
//  1. Blok pagar markdown ```c ... ```
//  2. Format lama di data seed: kalimat soal, baris kosong, lalu kode.
//
// Teks tanpa keduanya dianggap tidak punya kode (code = "").
func SplitCode(text string) (prompt, code string) {
	t := strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))

	if start := strings.Index(t, "```"); start >= 0 {
		rest := t[start+3:]
		if end := strings.Index(rest, "```"); end >= 0 {
			body := rest[:end]
			// Buang nama bahasa di baris pembuka (mis. "c").
			if nl := strings.Index(body, "\n"); nl >= 0 && !strings.ContainsAny(body[:nl], " \t{};()") {
				body = body[nl+1:]
			}
			after := strings.TrimSpace(rest[end+3:])
			prompt = strings.TrimSpace(t[:start])
			if after != "" {
				prompt = strings.TrimSpace(prompt + "\n" + after)
			}
			return prompt, strings.Trim(body, "\n")
		}
	}

	if loc := blankLine.FindStringIndex(t); loc != nil {
		prompt = strings.TrimSpace(t[:loc[0]])
		code = strings.TrimRight(t[loc[1]:], " \t\n")
		code = strings.TrimLeft(code, "\n") // indentasi baris pertama kode dipertahankan
		if prompt != "" && strings.TrimSpace(code) != "" {
			return prompt, code
		}
	}
	return t, ""
}

// CountSlots = jumlah slot kosong pada template.
func CountSlots(template string) int { return strings.Count(template, SlotMarker) }

// dragFillKey = potongan yang benar untuk slot 1..n (opsi benar menurut urutan id).
func dragFillKey(options []models.AnswerOption) []string {
	key := []string{}
	for _, o := range options {
		if o.IsCorrect {
			key = append(key, o.OptionText)
		}
	}
	return key
}

// CheckDragFill membandingkan potongan per slot dengan kunci. slots[i] = slot ke-i benar.
// Jawaban dianggap benar hanya jika semua slot terisi benar.
func CheckDragFill(key, submitted []string) (correct bool, slots []bool) {
	slots = make([]bool, len(key))
	correct = len(submitted) == len(key)
	for i := range key {
		slots[i] = i < len(submitted) && submitted[i] == key[i]
		if !slots[i] {
			correct = false
		}
	}
	return correct, slots
}

// shuffledTexts mengacak urutan potongan agar urutan di database (yang benar dulu)
// tidak membocorkan jawaban. Jawaban dicocokkan lewat teks, bukan indeks, sehingga
// urutan acak tidak memengaruhi penilaian.
func shuffledTexts(options []models.AnswerOption) []string {
	out := make([]string, 0, len(options))
	for _, o := range options {
		out = append(out, o.OptionText)
	}
	rand.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}
