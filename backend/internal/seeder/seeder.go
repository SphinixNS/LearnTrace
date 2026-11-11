package seeder

import (
	"encoding/json"
	"fmt"
	"time"

	"backend/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	adminEmail    = "admin@learntrace.test"
	adminPassword = "Admin123!"

	// Password seragam untuk seluruh guru dan siswa demo.
	teacherPass = "Guru123!"
	studentPass = "Siswa123!"
)

// teacherSeed adalah data awal guru. Guru pertama memakai email demo lama
// (guru@learntrace.test) agar akun yang tertulis di PANDUAN_RUN_PROJECT.md
// tetap berlaku.
type teacherSeed struct {
	Email   string
	Name    string
	Subject string
}

var teacherSeeds = []teacherSeed{
	{Email: "guru@learntrace.test", Name: "Budi Santoso", Subject: "Pemrograman Dasar"},
	{Email: "guru2@learntrace.test", Name: "Siti Rahmawati", Subject: "Basis Data"},
}

// classSeed adalah kelas beserta siswanya. Siswa pertama di Kelas A memakai
// email demo lama (siswa@learntrace.test) agar akun yang tertulis di
// PANDUAN_RUN_PROJECT.md tetap berlaku.
type studentSeed struct {
	Email     string
	Name      string
	ClassName string
}

var studentSeeds = []studentSeed{
	{Email: "siswa@learntrace.test", Name: "Andi Pratama", ClassName: "Kelas A"},
	{Email: "siswa2@learntrace.test", Name: "Rina Marlina", ClassName: "Kelas A"},
	{Email: "siswa3@learntrace.test", Name: "Fajar Nugroho", ClassName: "Kelas A"},
	{Email: "siswa4@learntrace.test", Name: "Putri Ayu Wulandari", ClassName: "Kelas B"},
	{Email: "siswa5@learntrace.test", Name: "Dimas Saputra", ClassName: "Kelas B"},
}

var classNames = []string{"Kelas A", "Kelas B"}

// classSubjectSeed adalah penautan mapel + guru ke kelas. Tugas demo memakai
// penautan pertama.
type classSubjectSeed struct {
	ClassName   string
	SubjectName string
	TeacherName string
}

var classSubjectSeeds = []classSubjectSeed{
	{ClassName: "Kelas A", SubjectName: "Pemrograman Dasar", TeacherName: "Budi Santoso"},
	{ClassName: "Kelas B", SubjectName: "Basis Data", TeacherName: "Siti Rahmawati"},
}

// demoAssignmentTitle adalah judul tugas demo. Pencarian idempotensi memakai
// pasangan (class_subject_id, title), jadi seeder bisa dijalankan berulang.
const demoAssignmentTitle = "Kuis Tertulis 1: Algoritma dan Basis Data"

// Run mengisi data awal dan data demo (BE-18). Aman dipanggil berulang karena
// setiap baris dicari dulu sebelum dibuat.
//
// Data yang dihasilkan: 1 admin, 2 guru (Budi Santoso memegang Pemrograman
// Dasar, Siti Rahmawati memegang Basis Data), 2 kelas (Kelas A dan Kelas B)
// berisi 5 siswa, penautan kelas-mapel-guru, serta 1 tugas terbit demo berisi
// 4 soal (essay, code, query, short) dengan 2 pengerjaan: Andi Pratama
// mengerjakan dengan mengetik lalu dinilai, Rina Marlina banyak menempel dan
// menunggu penilaian.
func Run(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		adminUser, err := ensureUser(tx, adminEmail, adminPassword, "admin")
		if err != nil {
			return err
		}
		if _, err := ensureAdmin(tx, adminUser); err != nil {
			return err
		}

		// Guru + mapel yang diampu (TeacherSubject).
		teachers := map[string]model.Teacher{}
		subjects := map[string]model.Subject{}
		for _, seed := range teacherSeeds {
			user, err := ensureUser(tx, seed.Email, teacherPass, "teacher")
			if err != nil {
				return err
			}
			teacher, err := ensureTeacher(tx, user, seed.Name)
			if err != nil {
				return err
			}
			subject, err := ensureSubject(tx, seed.Subject)
			if err != nil {
				return err
			}
			if err := ensureTeacherSubject(tx, teacher, subject); err != nil {
				return err
			}
			teachers[seed.Name] = teacher
			subjects[seed.Subject] = subject
		}

		// Kelas + siswa (ClassStudent).
		classes := map[string]model.Class{}
		students := map[string]model.Student{}
		for _, name := range classNames {
			class, err := ensureClass(tx, name)
			if err != nil {
				return err
			}
			classes[name] = class
		}
		for _, seed := range studentSeeds {
			user, err := ensureUser(tx, seed.Email, studentPass, "student")
			if err != nil {
				return err
			}
			student, err := ensureStudent(tx, user, seed.Name)
			if err != nil {
				return err
			}
			if err := ensureClassStudent(tx, classes[seed.ClassName], student); err != nil {
				return err
			}
			students[seed.Name] = student
		}

		// Penautan kelas-mapel-guru (ClassSubject).
		classSubjects := make([]model.ClassSubject, len(classSubjectSeeds))
		for i, seed := range classSubjectSeeds {
			classSubject, err := ensureClassSubject(tx, classes[seed.ClassName], subjects[seed.SubjectName], teachers[seed.TeacherName])
			if err != nil {
				return err
			}
			classSubjects[i] = classSubject
		}

		demoCreated, err := seedDemoAssignment(tx, classSubjects[0], teachers["Budi Santoso"], map[string]model.Student{
			"Andi Pratama": students["Andi Pratama"],
			"Rina Marlina": students["Rina Marlina"],
		})
		if err != nil {
			return err
		}

		if demoCreated {
			fmt.Printf("Seed selesai: 1 admin, %d guru, %d kelas, %d siswa, %d mapel, 1 tugas demo, 2 pengerjaan demo.\n",
				len(teacherSeeds), len(classNames), len(studentSeeds), len(teacherSeeds))
		} else {
			fmt.Printf("Seed selesai: 1 admin, %d guru, %d kelas, %d siswa, %d mapel (tugas demo sudah ada, blok demo dilewati).\n",
				len(teacherSeeds), len(classNames), len(studentSeeds), len(teacherSeeds))
		}
		fmt.Printf("  admin : %s / %s\n", adminEmail, adminPassword)
		fmt.Printf("  guru  : %s / %s (Budi Santoso - Pemrograman Dasar)\n", teacherSeeds[0].Email, teacherPass)
		fmt.Printf("          %s / %s (Siti Rahmawati - Basis Data)\n", teacherSeeds[1].Email, teacherPass)
		fmt.Printf("  siswa : %s / %s (Andi Pratama - Kelas A)\n", studentSeeds[0].Email, studentPass)
		fmt.Printf("          siswa2..siswa5@learntrace.test / %s\n", studentPass)
		return nil
	})
}

// seedDemoAssignment membuat tugas terbit demo beserta soal, dua pengerjaan,
// aktivitas, dan penilaian bila tugasnya belum ada. Kalau tugas sudah ada,
// seluruh blok demo dilewati agar data pengerjaan tidak dobel. Nilai kedua
// memberi tahu apakah blok demo benar-benar dibuat.
func seedDemoAssignment(tx *gorm.DB, classSubject model.ClassSubject, teacher model.Teacher, students map[string]model.Student) (bool, error) {
	var count int64
	if err := tx.Model(&model.Assignment{}).
		Where("class_subject_id = ? AND title = ?", classSubject.ID, demoAssignmentTitle).
		Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, nil
	}

	now := time.Now()
	dueAt := now.Add(7 * 24 * time.Hour)
	publishedAt := now.Add(-24 * time.Hour)
	instructions := "Kerjakan keempat soal berikut secara berurutan. " +
		"Soal essay dijawab dalam beberapa paragraf, soal kode ditulis dalam Python, " +
		"soal query ditulis dalam SQL, dan jawaban singkat cukup satu baris."
	assignment := model.Assignment{
		ClassSubjectID:     classSubject.ID,
		CreatedBy:          teacher.ID,
		Title:              demoAssignmentTitle,
		Instructions:       &instructions,
		DueAt:              dueAt,
		Status:             "published",
		PasteHigh:          70,
		PasteMedium:        30,
		AIReferenceEnabled: true,
		PublishedAt:        &publishedAt,
		CreatedAt:          publishedAt,
		UpdatedAt:          now,
	}
	if err := tx.Create(&assignment).Error; err != nil {
		return false, err
	}

	questions := []model.Question{
		{
			AssignmentID: assignment.ID,
			OrderNo:      1,
			Type:         "essay",
			Prompt:       "Jelaskan perbedaan antara array dan linked list, serta berikan contoh kondisi kapan masing-masing lebih tepat dipakai.",
			Weight:       30,
		},
		{
			AssignmentID: assignment.ID,
			OrderNo:      2,
			Type:         "code",
			Prompt:       "Buat fungsi Python jumlah_genap(daftar) yang mengembalikan jumlah semua bilangan genap dalam sebuah daftar.",
			Language:     strPtr("python"),
			Weight:       30,
		},
		{
			AssignmentID: assignment.ID,
			OrderNo:      3,
			Type:         "query",
			Prompt:       "Tulis query SQL untuk menampilkan rata-rata kolom nilai dari tabel Nilai milik siswa dengan siswa_id = 3.",
			Language:     strPtr("sql"),
			Weight:       20,
		},
		{
			AssignmentID: assignment.ID,
			OrderNo:      4,
			Type:         "short",
			Prompt:       "Berapa kompleksitas waktu pencarian biner dalam notasi big-O?",
			Weight:       20,
			AnswerKey:    strPtr("O(log n)"),
			AltKeywords:  json.RawMessage(`["logaritmik", "log n"]`),
		},
	}
	for i := range questions {
		if err := tx.Create(&questions[i]).Error; err != nil {
			return false, err
		}
	}

	// Pengerjaan Andi: mengetik sendiri lalu dinilai guru.
	if err := seedTypedSubmission(tx, assignment, questions, students["Andi Pratama"], teacher, now); err != nil {
		return false, err
	}
	// Pengerjaan Rina: banyak menempel, menunggu penilaian.
	if err := seedPastedSubmission(tx, assignment, questions, students["Rina Marlina"], now); err != nil {
		return false, err
	}
	return true, nil
}

// seedTypedSubmission membuat pengerjaan yang seluruh teksnya diketik dan
// sudah dinilai guru. Jawaban short ikut dinilai otomatis seperti saat siswa
// menekan tombol kumpulkan.
func seedTypedSubmission(tx *gorm.DB, assignment model.Assignment, questions []model.Question, student model.Student, teacher model.Teacher, now time.Time) error {
	startedAt := now.Add(-40 * time.Minute)
	submittedAt := now.Add(-15 * time.Minute)
	gradedAt := now.Add(-10 * time.Minute)
	submission := model.Submission{
		AssignmentID: assignment.ID,
		StudentID:    student.ID,
		Status:       "graded",
		ConsentAt:    &startedAt,
		StartedAt:    &startedAt,
		SubmittedAt:  &submittedAt,
		GradedAt:     &gradedAt,
		GradedBy:     &teacher.ID,
		CreatedAt:    startedAt,
		UpdatedAt:    gradedAt,
	}
	if err := tx.Create(&submission).Error; err != nil {
		return err
	}

	essayContent := "Array menyimpan elemen pada indeks berurutan dalam satu blok memori sehingga akses acak sangat cepat, tetapi ukurannya tetap dan menyisipkan elemen di tengah mahal. " +
		"Linked list menyimpan setiap elemen sebagai node berisi data dan pointer ke node berikutnya sehingga penyisipan dan penghapusan mudah, tetapi akses harus berjalan dari kepala daftar dan butuh memori tambahan untuk pointer. " +
		"Array lebih tepat dipakai saat data jarang berubah dan sering dibaca berdasarkan indeks, misalnya tabel nilai yang sudah final. Linked list lebih tepat dipakai saat data sering berubah ukurannya, misalnya antrean proses yang terus bertambah dan berkurang."
	codeContent := "def jumlah_genap(daftar):\n    total = 0\n    for angka in daftar:\n        if angka % 2 == 0:\n            total += angka\n    return total"
	queryContent := "SELECT AVG(nilai) AS rata_rata FROM Nilai WHERE siswa_id = 3;"
	shortContent := "O(log n)"

	contents := map[int]string{0: essayContent, 1: codeContent, 2: queryContent, 3: shortContent}
	answers := make([]model.Answer, len(questions))
	for i, question := range questions {
		content := contents[i]
		answer := model.Answer{SubmissionID: submission.ID, QuestionID: question.ID, Content: &content, CreatedAt: submittedAt, UpdatedAt: gradedAt}
		if err := tx.Create(&answer).Error; err != nil {
			return err
		}
		answers[i] = answer
	}

	// Penilaian manual essay, code, query; short dinilai otomatis saat submit.
	essayScore := 27.0
	codeScore := 25.0
	queryScore := 17.0
	shortScore := 20.0
	essayFeedback := "Penjelasan lengkap dan contohnya tepat."
	scores := map[int]float64{0: essayScore, 1: codeScore, 2: queryScore, 3: shortScore}
	autoGraded := map[int]bool{3: true}
	feedbacks := map[int]string{0: essayFeedback}
	for i := range answers {
		score := scores[i]
		answers[i].Score = &score
		answers[i].AutoGraded = autoGraded[i]
		if feedback, ok := feedbacks[i]; ok {
			answers[i].Feedback = &feedback
		}
		if err := tx.Model(&answers[i]).Updates(map[string]interface{}{
			"score":        score,
			"auto_graded":  autoGraded[i],
			"feedback":     answers[i].Feedback,
			"updated_at":   gradedAt,
		}).Error; err != nil {
			return err
		}
	}

	totalScore := essayScore + codeScore + queryScore + shortScore
	generalFeedback := "Jawaban lengkap dan jelas, pertahankan."
	if err := tx.Model(&submission).Updates(map[string]interface{}{
		"total_score":      totalScore,
		"general_feedback": generalFeedback,
	}).Error; err != nil {
		return err
	}

	// Aktivitas Andi: seluruh panjang teks diketik (tidak ada paste), level
	// rendah. Ketikan disebar sepanjang 25 menit pengerjaan (jarak startedAt
	// ke submittedAt) dalam potongan kecil supaya CPM yang dihitung server
	// masuk rentang manusia, bukan ribuan karakter per menit.
	const (
		typingWindowMs = 25 * 60 * 1000 // jarak startedAt ke submittedAt
		typeChunkChars = 20
		firstTypeAtMs  = 20000
		lastTypeAtMs   = 1480000
	)
	seq := 0
	addEvent := func(eventType string, answerID *int64, offsetMs, length int) error {
		seq++
		payload := []byte(`{}`)
		if length > 0 {
			payload = []byte(fmt.Sprintf(`{"length":%d}`, length))
		}
		event := model.ActivityEvent{
			SubmissionID:   submission.ID,
			AnswerID:       answerID,
			Seq:            seq,
			Type:           eventType,
			ClientOffsetMs: offsetMs,
			Payload:        payload,
			CreatedAt:      startedAt.Add(time.Duration(offsetMs) * time.Millisecond),
		}
		return tx.Create(&event).Error
	}

	if err := addEvent("session_start", nil, 0, 0); err != nil {
		return err
	}

	// Total ketikan per soal dibagi menjadi potongan kecil. Jumlah karakter
	// per soal tetap sama dengan cerita demo sebelumnya.
	typedTotals := map[int]int{0: 865, 1: 195, 2: 55, 3: 8}
	type typeChunk struct {
		answerIdx int
		answerID  int64
		length    int
	}
	chunks := make([]typeChunk, 0, 64)
	for i, answer := range answers {
		remaining := typedTotals[i]
		for remaining > 0 {
			size := typeChunkChars
			if remaining < size {
				size = remaining
			}
			chunks = append(chunks, typeChunk{answerIdx: i, answerID: answer.ID, length: size})
			remaining -= size
		}
	}

	// Ketikan disebar merata dari menit pertama sampai menjelang submit, dan
	// setiap perpindahan soal ditandai event question_switch.
	step := (lastTypeAtMs - firstTypeAtMs) / (len(chunks) - 1)
	prevAnswerIdx := -1
	for k, chunk := range chunks {
		offsetMs := firstTypeAtMs + k*step
		if prevAnswerIdx != chunk.answerIdx {
			if err := addEvent("question_switch", nil, offsetMs-5000, 0); err != nil {
				return err
			}
			prevAnswerIdx = chunk.answerIdx
		}
		answerID := chunk.answerID
		if err := addEvent("type", &answerID, offsetMs, chunk.length); err != nil {
			return err
		}
	}
	if err := addEvent("submit", nil, typingWindowMs, 0); err != nil {
		return err
	}
	return nil
}

// seedPastedSubmission membuat pengerjaan yang sebagian besar isinya ditempel,
// lengkap dengan keluar tab tepat sebelum menempel, sehingga levelnya tinggi.
func seedPastedSubmission(tx *gorm.DB, assignment model.Assignment, questions []model.Question, student model.Student, now time.Time) error {
	startedAt := now.Add(-35 * time.Minute)
	submittedAt := now.Add(-12 * time.Minute)
	submission := model.Submission{
		AssignmentID: assignment.ID,
		StudentID:    student.ID,
		Status:       "submitted",
		ConsentAt:    &startedAt,
		StartedAt:    &startedAt,
		SubmittedAt:  &submittedAt,
		CreatedAt:    startedAt,
		UpdatedAt:    submittedAt,
	}
	if err := tx.Create(&submission).Error; err != nil {
		return err
	}

	essayContent := "Array dan linked list sama-sama dipakai untuk menyimpan kumpulan data. " +
		"Array menyimpan elemen secara berurutan di memori sehingga akses berdasarkan indeks sangat cepat, tetapi ukurannya tetap dan penyisipan di tengah memerlukan penggeseran elemen. " +
		"Linked list menyimpan setiap elemen sebagai node yang berisi data dan pointer ke node berikutnya sehingga penyisipan dan penghapusan hanya perlu mengubah pointer, tetapi akses harus dilakukan berurutan dari kepala daftar dan setiap node butuh memori tambahan. " +
		"Array cocok untuk data yang sering dibaca berdasarkan posisi, sedangkan linked list cocok untuk data yang sering bertambah atau berkurang di tengah koleksi."
	codeContent := "def jumlah_genap(daftar):\n    return sum(x for x in daftar if x % 2 == 0)"
	queryContent := "SELECT AVG(nilai) AS rata_rata FROM Nilai WHERE siswa_id = 3;"
	shortContent := "O(log n)"

	answers := make([]model.Answer, len(questions))
	pasted := map[int]string{0: essayContent, 1: codeContent, 2: queryContent}
	typed := map[int]string{3: shortContent}
	for i, question := range questions {
		content := pasted[i]
		if content == "" {
			content = typed[i]
		}
		answer := model.Answer{SubmissionID: submission.ID, QuestionID: question.ID, Content: &content, CreatedAt: submittedAt, UpdatedAt: submittedAt}
		if err := tx.Create(&answer).Error; err != nil {
			return err
		}
		answers[i] = answer
	}

	// Aktivitas Rina: keluar tab sebentar lalu kembali dan menempel
	// besar-besaran. Jarak tab_hidden ke paste pertama dijaga di bawah 30
	// detik supaya indikator tab_leave_before_paste benar-benar aktif,
	// sesuai cerita "keluar tab tepat sebelum menempel".
	events := []struct {
		seq         int
		eventType   string
		answerID    *int64
		offsetMs    int
		payloadFunc func() []byte
	}{
		{1, "session_start", nil, 0, func() []byte { return []byte(`{}`) }},
		{2, "tab_hidden", nil, 95000, func() []byte { return []byte(`{}`) }},
		{3, "tab_visible", nil, 100000, func() []byte { return []byte(`{}`) }},
		{4, "paste", &answers[0].ID, 110000, func() []byte { return pastePayload(essayContent) }},
		{5, "paste", &answers[1].ID, 120000, func() []byte { return pastePayload(codeContent) }},
		{6, "paste", &answers[2].ID, 130000, func() []byte { return pastePayload(queryContent) }},
		{7, "type", &answers[3].ID, 135000, func() []byte { return []byte(`{"length":8}`) }},
		{8, "submit", nil, 150000, func() []byte { return []byte(`{}`) }},
	}
	for _, e := range events {
		event := model.ActivityEvent{
			SubmissionID:   submission.ID,
			AnswerID:       e.answerID,
			Seq:            e.seq,
			Type:           e.eventType,
			ClientOffsetMs: e.offsetMs,
			Payload:        e.payloadFunc(),
			CreatedAt:      startedAt.Add(time.Duration(e.offsetMs) * time.Millisecond),
		}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}
	}
	return nil
}

// pastePayload membangun payload paste berisi panjang teks yang ditempel.
func pastePayload(content string) []byte {
	return []byte(fmt.Sprintf(`{"length":%d}`, len([]rune(content))))
}

func strPtr(value string) *string {
	return &value
}

func ensureUser(tx *gorm.DB, email, password, role string) (model.User, error) {
	var user model.User
	result := tx.Where("email = ?", email).Limit(1).Find(&user)
	if result.Error != nil {
		return user, result.Error
	}
	if result.RowsAffected > 0 {
		return user, nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return user, err
	}

	user = model.User{
		Email:              email,
		PasswordHash:       string(hash),
		Role:               role,
		IsActive:           true,
		MustChangePassword: true,
	}
	return user, tx.Create(&user).Error
}

func ensureAdmin(tx *gorm.DB, user model.User) (model.Admin, error) {
	var admin model.Admin
	err := tx.Where("user_id = ?", user.ID).
		FirstOrCreate(&admin, model.Admin{UserID: user.ID, Name: "Administrator"}).Error
	return admin, err
}

func ensureTeacher(tx *gorm.DB, user model.User, name string) (model.Teacher, error) {
	var teacher model.Teacher
	err := tx.Where("user_id = ?", user.ID).
		FirstOrCreate(&teacher, model.Teacher{UserID: user.ID, Name: name}).Error
	return teacher, err
}

func ensureStudent(tx *gorm.DB, user model.User, name string) (model.Student, error) {
	var student model.Student
	err := tx.Where("user_id = ?", user.ID).
		FirstOrCreate(&student, model.Student{UserID: user.ID, Name: name}).Error
	return student, err
}

func ensureClass(tx *gorm.DB, name string) (model.Class, error) {
	var class model.Class
	err := tx.Where("name = ?", name).FirstOrCreate(&class, model.Class{Name: name}).Error
	return class, err
}

func ensureSubject(tx *gorm.DB, name string) (model.Subject, error) {
	var subject model.Subject
	err := tx.Where("name = ?", name).FirstOrCreate(&subject, model.Subject{Name: name}).Error
	return subject, err
}

func ensureTeacherSubject(tx *gorm.DB, teacher model.Teacher, subject model.Subject) error {
	var teacherSubject model.TeacherSubject
	return tx.Where("teacher_id = ? AND subject_id = ?", teacher.ID, subject.ID).
		FirstOrCreate(&teacherSubject, model.TeacherSubject{TeacherID: teacher.ID, SubjectID: subject.ID}).Error
}

func ensureClassStudent(tx *gorm.DB, class model.Class, student model.Student) error {
	var classStudent model.ClassStudent
	return tx.Where("student_id = ?", student.ID).
		FirstOrCreate(&classStudent, model.ClassStudent{ClassID: class.ID, StudentID: student.ID}).Error
}

func ensureClassSubject(tx *gorm.DB, class model.Class, subject model.Subject, teacher model.Teacher) (model.ClassSubject, error) {
	var classSubject model.ClassSubject
	err := tx.Where("class_id = ? AND subject_id = ?", class.ID, subject.ID).
		FirstOrCreate(&classSubject, model.ClassSubject{
			ClassID:   class.ID,
			SubjectID: subject.ID,
			TeacherID: teacher.ID,
		}).Error
	return classSubject, err
}
