package content

import (
	"reflect"
	"testing"

	"codelingo/backend/internal/models"
)

func TestSplitCode_LegacyBlankLineFormat(t *testing.T) {
	text := "Apa output kode berikut?\n\nint a = 2;\nif (a > 1) {\n    printf(\"ok\");\n}"
	prompt, code := SplitCode(text)
	if prompt != "Apa output kode berikut?" {
		t.Errorf("prompt = %q", prompt)
	}
	want := "int a = 2;\nif (a > 1) {\n    printf(\"ok\");\n}"
	if code != want {
		t.Errorf("code = %q, mau %q", code, want)
	}
}

func TestSplitCode_KeepsLeadingIndentOfFirstCodeLine(t *testing.T) {
	_, code := SplitCode("Soal?\n\n    x = 1;\n    y = 2;")
	if code != "    x = 1;\n    y = 2;" {
		t.Errorf("code = %q", code)
	}
}

func TestSplitCode_FencedBlock(t *testing.T) {
	prompt, code := SplitCode("Apa output?\n```c\nprintf(\"%d\", 5);\n```")
	if prompt != "Apa output?" || code != `printf("%d", 5);` {
		t.Errorf("prompt=%q code=%q", prompt, code)
	}
}

func TestSplitCode_PlainTextHasNoCode(t *testing.T) {
	text := "Apa keuntungan utama memakai fungsi?"
	prompt, code := SplitCode(text)
	if prompt != text || code != "" {
		t.Errorf("prompt=%q code=%q", prompt, code)
	}
}

func TestSplitCode_CRLF(t *testing.T) {
	prompt, code := SplitCode("Soal?\r\n\r\nint x;")
	if prompt != "Soal?" || code != "int x;" {
		t.Errorf("prompt=%q code=%q", prompt, code)
	}
}

func TestCountSlots(t *testing.T) {
	if n := CountSlots("{{}} main() { return {{}}; }"); n != 2 {
		t.Errorf("CountSlots = %d, mau 2", n)
	}
	if n := CountSlots("tanpa slot"); n != 0 {
		t.Errorf("CountSlots = %d, mau 0", n)
	}
}

func TestCheckDragFill(t *testing.T) {
	key := []string{"int", "return"}

	ok, slots := CheckDragFill(key, []string{"int", "return"})
	if !ok || !reflect.DeepEqual(slots, []bool{true, true}) {
		t.Errorf("benar: ok=%v slots=%v", ok, slots)
	}

	ok, slots = CheckDragFill(key, []string{"int", "void"})
	if ok || !reflect.DeepEqual(slots, []bool{true, false}) {
		t.Errorf("salah satu: ok=%v slots=%v", ok, slots)
	}

	ok, slots = CheckDragFill(key, []string{"return", "int"})
	if ok || !reflect.DeepEqual(slots, []bool{false, false}) {
		t.Errorf("tertukar: ok=%v slots=%v", ok, slots)
	}

	if ok, _ = CheckDragFill(key, []string{"int"}); ok {
		t.Error("jawaban kurang slot tidak boleh benar")
	}
}

func TestDragFillKeyFollowsOptionOrder(t *testing.T) {
	opts := []models.AnswerOption{
		{OptionText: "int", IsCorrect: true},
		{OptionText: "void", IsCorrect: false},
		{OptionText: "return", IsCorrect: true},
	}
	if got := dragFillKey(opts); !reflect.DeepEqual(got, []string{"int", "return"}) {
		t.Errorf("key = %v", got)
	}
	if len(shuffledTexts(opts)) != 3 {
		t.Error("bank harus memuat semua opsi")
	}
}
