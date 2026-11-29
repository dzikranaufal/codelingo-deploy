// Perintah ini MENAMBAH soal melengkapi kode (drag-and-drop) ke pelajaran yang sudah ada.
//
//	go run ./cmd/seed_dragfill
//
// Sifatnya hanya menambah dan aman dijalankan berulang: soal dengan teks yang sama pada
// pelajaran yang sama dilewati, pelajaran yang tidak ditemukan dilewati, dan tidak ada
// data yang dihapus atau diubah. Progres pengguna yang sudah selesai tidak terpengaruh.
package main

import (
	"fmt"
	"log"

	"codelingo/backend/internal/config"
	"codelingo/backend/internal/content"
	"codelingo/backend/internal/database"
	"codelingo/backend/internal/models"

	"gorm.io/gorm"
)

type sample struct {
	Path        string
	Lesson      string
	Text        string   // kalimat soal, baris kosong, kode dengan {{}} untuk tiap slot
	Explanation string
	Correct     []string // potongan benar menurut urutan slot
	Distractors []string // pengecoh
}

var samples = []sample{
	{
		Path: "Basic Concepts", Lesson: "Struktur Program dan Output",
		Text:        "Lengkapi program C berikut agar mencetak teks Halo.\n\n#include <stdio.h>\n\n{{}} main() {\n    {{}}(\"Halo\");\n    return 0;\n}",
		Explanation: "Fungsi main() mengembalikan int, dan printf dipakai untuk mencetak teks ke layar.",
		Correct:     []string{"int", "printf"},
		Distractors: []string{"void", "print", "scanf"},
	},
	{
		Path: "Basic Concepts", Lesson: "Variabel dan Konstanta",
		Text:        "Lengkapi kode untuk mendeklarasikan variabel bilangan bulat umur dengan nilai awal 17.\n\n{{}} umur {{}} 17;",
		Explanation: "int adalah tipe bilangan bulat, dan satu tanda = dipakai untuk memberi nilai (assignment).",
		Correct:     []string{"int", "="},
		Distractors: []string{"float", "=="},
	},
	{
		Path: "Conditionals and Loops", Lesson: "if, else, dan else if",
		Text:        "Lengkapi kode agar mencetak Lulus jika nilai lebih besar atau sama dengan 75, selain itu Remedial.\n\nif (nilai {{}} 75) {\n    printf(\"Lulus\");\n} {{}} {\n    printf(\"Remedial\");\n}",
		Explanation: "Operator >= berarti lebih besar atau sama dengan, dan else menangani kondisi sebaliknya.",
		Correct:     []string{">=", "else"},
		Distractors: []string{"<=", "elif"},
	},
	{
		Path: "Conditionals and Loops", Lesson: "Perulangan for",
		Text:        "Lengkapi perulangan agar mencetak angka 1 sampai 5.\n\nfor (int i = 1; i {{}} 5; {{}}) {\n    printf(\"%d \", i);\n}",
		Explanation: "Kondisi i <= 5 membuat angka 5 ikut tercetak, dan i++ menaikkan i satu per satu.",
		Correct:     []string{"<=", "i++"},
		Distractors: []string{"<", "i--"},
	},
	{
		Path: "Arrays & Strings", Lesson: "Dasar Array",
		Text:        "Lengkapi kode: array berisi tepat tiga angka, lalu cetak elemen pertamanya.\n\nint angka[{{}}] = {10, 20, 30};\nprintf(\"%d\", angka[{{}}]);",
		Explanation: "Tiga elemen berarti ukuran 3, dan indeks array dimulai dari 0 sehingga elemen pertama adalah angka[0].",
		Correct:     []string{"3", "0"},
		Distractors: []string{"1", "4"},
	},
	{
		Path: "Functions & Pointers", Lesson: "Dasar Fungsi",
		Text:        "Lengkapi fungsi yang mengembalikan hasil penjumlahan dua bilangan.\n\n{{}} tambah(int a, int b) {\n    {{}} a + b;\n}",
		Explanation: "Fungsi yang mengembalikan bilangan bulat bertipe int, dan return mengirim nilai ke pemanggil.",
		Correct:     []string{"int", "return"},
		Distractors: []string{"void", "print"},
	},
	{
		Path: "Functions & Pointers", Lesson: "Dasar Pointer",
		Text:        "Lengkapi kode agar p menyimpan alamat x, lalu cetak nilai x lewat pointer.\n\nint x = 7;\nint *p = {{}}x;\nprintf(\"%d\", {{}}p);",
		Explanation: "Operator & mengambil alamat variabel, sedangkan * pada pointer mengambil nilai yang ditunjuknya.",
		Correct:     []string{"&", "*"},
		Distractors: []string{"%", "&&"},
	},
}

func (s sample) validate() error {
	prompt, code := content.SplitCode(s.Text)
	if prompt == "" {
		return fmt.Errorf("kalimat soal kosong")
	}
	if n := content.CountSlots(code); n != len(s.Correct) || n == 0 {
		return fmt.Errorf("%d slot tetapi %d potongan benar", n, len(s.Correct))
	}
	if len(s.Distractors) == 0 {
		return fmt.Errorf("butuh minimal satu pengecoh")
	}
	seen := map[string]bool{}
	for _, p := range append(append([]string{}, s.Correct...), s.Distractors...) {
		if p == "" || seen[p] {
			return fmt.Errorf("potongan kosong atau kembar: %q", p)
		}
		seen[p] = true
	}
	return nil
}

func lessonID(db *gorm.DB, path, title string) (uint, error) {
	var ids []uint
	err := db.Table("lessons AS l").
		Joins("JOIN learning_path_lessons plp ON plp.lesson_id = l.id").
		Joins("JOIN learning_paths lp ON lp.id = plp.learning_path_id").
		Where("lp.name = ? AND l.title = ?", path, title).
		Limit(1).Pluck("l.id", &ids).Error
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	return ids[0], nil
}

func addSample(db *gorm.DB, s sample) (string, error) {
	id, err := lessonID(db, s.Path, s.Lesson)
	if err != nil {
		return "", err
	}
	if id == 0 {
		return "dilewati (pelajaran tidak ditemukan)", nil
	}

	var exists int64
	if err := db.Model(&models.Question{}).
		Where("lesson_id = ? AND question_text = ?", id, s.Text).Count(&exists).Error; err != nil {
		return "", err
	}
	if exists > 0 {
		return "dilewati (sudah ada)", nil
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		q := models.Question{
			LessonID: id, QuestionText: s.Text, QuestionType: models.QuestionTypeDragFill,
			XPReward: 10, Explanation: s.Explanation,
		}
		if err := tx.Create(&q).Error; err != nil {
			return err
		}
		// Potongan benar dibuat lebih dulu dan berurutan: urutan id = urutan slot.
		for _, text := range s.Correct {
			o := models.AnswerOption{QuestionID: q.ID, OptionText: text, IsCorrect: true}
			if err := tx.Create(&o).Error; err != nil {
				return err
			}
		}
		for _, text := range s.Distractors {
			o := models.AnswerOption{QuestionID: q.ID, OptionText: text, IsCorrect: false}
			if err := tx.Create(&o).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return "ditambahkan", nil
}

func main() {
	for i, s := range samples {
		if err := s.validate(); err != nil {
			log.Fatalf("contoh soal #%d tidak valid: %v", i+1, err)
		}
	}

	cfg := config.Load()
	if err := cfg.ApplyTimezone(); err != nil {
		log.Fatal(err)
	}
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("gagal terhubung ke database: %v", err)
	}

	for _, s := range samples {
		status, err := addSample(db, s)
		if err != nil {
			log.Fatalf("%s / %s: %v", s.Path, s.Lesson, err)
		}
		log.Printf("%s / %s: %s", s.Path, s.Lesson, status)
	}
}
