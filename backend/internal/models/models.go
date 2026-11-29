package models

import "time"

const (
	RoleUser  = "user"
	RoleAdmin = "admin"

	ProgressNotStarted = "not_started"
	ProgressInProgress = "in_progress"
	ProgressCompleted  = "completed"
)

// Tipe soal (kolom questions.question_type).
const (
	QuestionTypeMultipleChoice = "multiple_choice"
	// QuestionTypeDragFill = melengkapi kode dengan drag-and-drop. question_text berisi
	// kalimat soal, baris kosong, lalu kode dengan penanda {{}} untuk tiap slot.
	// Opsi is_correct=true adalah potongan untuk slot 1, 2, 3, ... (menurut urutan id);
	// opsi is_correct=false adalah pengecoh.
	QuestionTypeDragFill = "dragfill"
)

// All mengembalikan seluruh model untuk AutoMigrate.
// GORM mengurutkan pembuatan tabel berdasarkan dependensi foreign key.
func All() []interface{} {
	return []interface{}{
		&User{},
		&LearningPath{},
		&Lesson{},
		&LearningPathLesson{},
		&Progress{},
		&Question{},
		&AnswerOption{},
		&QuizAttempt{},
		&Achievement{},
		&UserAchievement{},
		&Language{},
		&UserLanguage{},
		&XPEvent{},
		&StreakFreezeDay{},
		&QuestClaim{},
		&UserMedia{},
		&Follow{},
		&EmailToken{},
	}
}

// User (ERD: User). Kolom password menyimpan HASH (bcrypt), bukan plaintext.
type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:100;not null" json:"name"`
	Username  string    `gorm:"size:30;not null;uniqueIndex" json:"username"`
	Email     string    `gorm:"size:100;not null;uniqueIndex" json:"email"`
	Age       int       `gorm:"not null" json:"age"`
	Password  string    `gorm:"size:255;not null" json:"-"`
	Role      string    `gorm:"size:20;not null;default:user;index" json:"role"`
	// EmailVerifiedAt = kapan email diverifikasi. NULL = belum; akun belum terverifikasi
	// tidak bisa login. Akun yang sudah ada sebelum fitur ini dianggap terverifikasi oleh
	// database.Migrate (sekali, saat kolom ini pertama kali dibuat).
	EmailVerifiedAt *time.Time `gorm:"index" json:"-"`
	XP        int       `gorm:"not null;default:0;check:chk_users_xp,xp >= 0" json:"xp"`
	Level     int       `gorm:"not null;default:1;check:chk_users_level,level >= 1" json:"level"`
	Lives     int       `gorm:"not null;default:5;check:chk_users_lives,lives >= 0" json:"lives"`
	// LivesUpdatedAt = patokan waktu regenerasi nyawa (1 nyawa per 30 menit).
	// NULL pada akun lama dianggap "sekarang". Lihat internal/content/rules.go.
	LivesUpdatedAt *time.Time `gorm:"index" json:"-"`
	// Gems = permata (mata uang toko). Didapat dari pelajaran dan hadiah misi,
	// dipakai di toko. Hanya backend yang boleh mengubahnya.
	Gems int `gorm:"not null;default:0;check:chk_users_gems,gems >= 0" json:"-"`
	// StreakFreezes = jumlah Pembeku Runtunan yang dimiliki (maks. 2).
	StreakFreezes int `gorm:"not null;default:0;check:chk_users_streak_freezes,streak_freezes >= 0" json:"-"`
	// StatusEmoji = status di papan skor. Kosong = tanpa status. Nilai yang boleh
	// ada di internal/leaderboard/status.go.
	StatusEmoji string    `gorm:"size:16;not null;default:''" json:"-"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// XPEvent = buku besar XP: satu baris setiap kali user mendapat XP. users.xp tetap
// menjadi total, tabel ini dipakai untuk peringkat mingguan dan misi harian.
type XPEvent struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	UserID   uint   `gorm:"not null;index:idx_xp_events_user_created,priority:1" json:"user_id"`
	Amount   int    `gorm:"not null;check:chk_xp_events_amount,amount > 0" json:"amount"`
	Source   string `gorm:"size:30;not null" json:"source"` // mis. "lesson"
	SourceID *uint  `json:"source_id"`
	// CreatedAt juga diindeks sendiri untuk query rentang waktu lintas user.
	CreatedAt time.Time `gorm:"not null;index:idx_xp_events_user_created,priority:2;index:idx_xp_events_created" json:"created_at"`

	User User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}

// StreakFreezeDay = hari yang "dibekukan": dihitung aktif untuk runtunan walau
// user tidak belajar. Dibuat otomatis saat Pembeku Runtunan terpakai.
type StreakFreezeDay struct {
	UserID uint      `gorm:"primaryKey;autoIncrement:false" json:"user_id"`
	Day    time.Time `gorm:"primaryKey;type:date;autoIncrement:false" json:"day"`

	User User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}

// QuestClaim = hadiah misi harian yang sudah diklaim. Kunci utama gabungan
// mencegah klaim ganda untuk misi dan hari yang sama.
type QuestClaim struct {
	UserID  uint      `gorm:"primaryKey;autoIncrement:false" json:"user_id"`
	QuestID string    `gorm:"primaryKey;size:30" json:"quest_id"`
	Day     time.Time `gorm:"primaryKey;type:date;autoIncrement:false" json:"day"`

	User User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}


// EmailToken = token sekali pakai untuk verifikasi email (purpose "verify") dan reset
// password (purpose "reset"). Yang disimpan hanya hash SHA-256 token, sehingga isi tabel
// tidak cukup untuk membuat tautan yang valid.
type EmailToken struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"not null;index:idx_email_tokens_user_purpose,priority:1" json:"user_id"`
	Purpose   string     `gorm:"size:20;not null;index:idx_email_tokens_user_purpose,priority:2;check:chk_email_tokens_purpose,purpose IN ('verify','reset')" json:"purpose"`
	TokenHash string     `gorm:"size:64;not null;uniqueIndex" json:"-"`
	ExpiresAt time.Time  `gorm:"not null" json:"expires_at"`
	UsedAt    *time.Time `json:"used_at"`
	CreatedAt time.Time  `json:"created_at"`

	User User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}

// UserMedia = foto profil (kind "avatar") dan banner (kind "banner") milik user.
// Gambar disimpan di database (bytea) dan hanya diakses lewat backend, sehingga
// tidak butuh bucket storage terpisah. Satu user paling banyak satu baris per jenis.
type UserMedia struct {
	UserID      uint      `gorm:"primaryKey;autoIncrement:false" json:"user_id"`
	Kind        string    `gorm:"primaryKey;size:10;check:chk_user_media_kind,kind IN ('avatar','banner')" json:"kind"`
	ContentType string    `gorm:"size:50;not null" json:"content_type"`
	Data        []byte    `gorm:"type:bytea;not null" json:"-"`
	SizeBytes   int       `gorm:"not null;check:chk_user_media_size,size_bytes > 0" json:"size_bytes"`
	UpdatedAt   time.Time `gorm:"not null" json:"updated_at"`

	User User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}

func (UserMedia) TableName() string { return "user_media" }

// Follow = relasi "follower mengikuti following". Kunci utama gabungan mencegah
// follow ganda; check mencegah mengikuti diri sendiri.
type Follow struct {
	FollowerID  uint      `gorm:"primaryKey;autoIncrement:false;check:chk_follows_not_self,follower_id <> following_id" json:"follower_id"`
	FollowingID uint      `gorm:"primaryKey;autoIncrement:false;index:idx_follows_following" json:"following_id"`
	CreatedAt   time.Time `gorm:"not null" json:"created_at"`

	Follower  User `gorm:"foreignKey:FollowerID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	Following User `gorm:"foreignKey:FollowingID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}

// LearningPath (ERD: Learning_Path).
type LearningPath struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
		LanguageID  *uint     `gorm:"index" json:"language_id"`
	OrderIndex  int       `gorm:"not null;default:1" json:"order_index"`
	Language    *Language `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"-"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Lesson (ERD: Materi).
type Lesson struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `gorm:"size:150;not null" json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	Level       int       `gorm:"not null;default:1" json:"level"`
	OrderIndex  int       `gorm:"not null;default:0" json:"order_index"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// LearningPathLesson (ERD: Path_Materi), relasi N-N dengan kolom urutan.
type LearningPathLesson struct {
	LearningPathID uint `gorm:"primaryKey;autoIncrement:false" json:"learning_path_id"`
	LessonID       uint `gorm:"primaryKey;autoIncrement:false" json:"lesson_id"`
	OrderIndex     int  `gorm:"not null;default:0" json:"order_index"`
	

	LearningPath LearningPath `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	Lesson       Lesson       `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}

// Progress (ERD: Progress). Satu user hanya punya satu progress per lesson.
type Progress struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_progress_user_lesson" json:"user_id"`
	LessonID  uint      `gorm:"not null;uniqueIndex:idx_progress_user_lesson;index" json:"lesson_id"`
	Status    string    `gorm:"size:30;not null;default:not_started" json:"status"`
	Score     int       `gorm:"not null;default:0" json:"score"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User   User   `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	Lesson Lesson `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}

func (Progress) TableName() string { return "progress" }

// Question (ERD: Quiz).
type Question struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	LessonID     uint      `gorm:"not null;index" json:"lesson_id"`
	QuestionText string    `gorm:"type:text;not null" json:"question_text"`
	QuestionType string    `gorm:"size:50;not null" json:"question_type"`
	XPReward    int    `gorm:"not null;default:10" json:"xp_reward"`
	Explanation string `gorm:"type:text" json:"explanation"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	

	Lesson Lesson `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}

// AnswerOption (ERD: Jawaban) = opsi/kunci jawaban milik sebuah soal.
type AnswerOption struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	QuestionID uint      `gorm:"not null;index" json:"question_id"`
	OptionText string    `gorm:"type:text;not null" json:"option_text"`
	IsCorrect  bool      `gorm:"not null;default:false" json:"is_correct"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Question Question `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}

// QuizAttempt (BARU, usulan poin 6) = riwayat jawaban yang dikirim user.
type QuizAttempt struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	UserID           uint      `gorm:"not null;index" json:"user_id"`
	QuestionID       uint      `gorm:"not null;index" json:"question_id"`
	SelectedOptionID *uint     `gorm:"index" json:"selected_option_id"`
	SubmittedAnswer  *string   `gorm:"type:text" json:"submitted_answer"`
	IsCorrect        bool      `gorm:"not null;default:false" json:"is_correct"`
	CreatedAt        time.Time `json:"created_at"`

	User           User          `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	Question       Question      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	SelectedOption *AnswerOption `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"-"`
}

// Achievement (ERD: Achievement). Kolom "syarat" (text) diganti
// criteria_type + criteria_value agar bisa dievaluasi backend (usulan poin 8).
type Achievement struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Name          string    `gorm:"size:100;not null" json:"name"`
	Description   string    `gorm:"type:text" json:"description"`
	CriteriaType  string    `gorm:"size:50;not null" json:"criteria_type"`
	CriteriaValue int       `gorm:"not null;default:0" json:"criteria_value"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// UserAchievement (ERD: User_Achievement).
type UserAchievement struct {
	UserID        uint      `gorm:"primaryKey;autoIncrement:false" json:"user_id"`
	AchievementID uint      `gorm:"primaryKey;autoIncrement:false" json:"achievement_id"`
	EarnedAt      time.Time `gorm:"type:date;not null" json:"earned_at"`

	User        User        `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	Achievement Achievement `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}