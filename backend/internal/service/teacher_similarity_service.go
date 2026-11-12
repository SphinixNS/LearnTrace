package service

import (
	"encoding/json"
	"errors"
	"sort"
	"time"

	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/similarity"
)

// ErrSimilarityQuestionInvalid dikembalikan saat question_id yang diminta
// bukan bagian dari tugas tersebut.
var ErrSimilarityQuestionInvalid = errors.New("question_id tidak termasuk dalam tugas ini")

// fallbackSimilarityHigh dan fallbackSimilarityMedium dipakai hanya bila ambang
// tugas belum terisi (data lama). Tugas baru selalu membawa ambang dari
// Pengaturan Sistem saat dibuat.
const (
	fallbackSimilarityHigh   = 90.0
	fallbackSimilarityMedium = 80.0
)

// similarityScoreEpsilon meredam galat pembulatan float saat membandingkan
// skor dengan ambang persen, misal 0.8*100 = 80.00000000000001.
const similarityScoreEpsilon = 1e-9

// TeacherSimilarityService melayani BE-22.
type TeacherSimilarityService interface {
	ListAssignmentSimilarities(userID, assignmentID int64, questionID *int64, page, limit int) (*dto.TeacherSimilarityListResponse, error)
}

type teacherSimilarityService struct {
	teacherRepo repository.TeacherRepository
	repo        repository.SimilarityRepository
	now         func() time.Time
}

func NewTeacherSimilarityService(teacherRepo repository.TeacherRepository, repo repository.SimilarityRepository) TeacherSimilarityService {
	return &teacherSimilarityService{teacherRepo: teacherRepo, repo: repo, now: time.Now}
}

type similarityPairKey struct {
	a int64
	b int64
}

// ListAssignmentSimilarities menghitung pasangan jawaban per soal lalu memakai
// cache SimilarityResult untuk pasangan yang jawabannya belum berubah.
func (s *teacherSimilarityService) ListAssignmentSimilarities(userID, assignmentID int64, questionID *int64, page, limit int) (*dto.TeacherSimilarityListResponse, error) {
	if assignmentID < 1 {
		return nil, ErrAssignmentNotFound
	}
	if questionID != nil && *questionID < 1 {
		return nil, ErrSimilarityQuestionInvalid
	}

	teacher, err := s.teacherRepo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	detail, err := s.teacherRepo.FindAssignmentByID(assignmentID)
	if err != nil {
		if errors.Is(err, repository.ErrAssignmentNotFound) {
			return nil, ErrAssignmentNotFound
		}
		return nil, err
	}

	isOwner, err := s.teacherRepo.CheckAssignmentOwnership(assignmentID, teacher.ID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, ErrAssignmentForbidden
	}

	if questionID != nil {
		belongs, err := s.repo.QuestionBelongsToAssignment(assignmentID, *questionID)
		if err != nil {
			return nil, err
		}
		if !belongs {
			return nil, ErrSimilarityQuestionInvalid
		}
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	answers, err := s.repo.ListSimilarityAnswers(assignmentID, questionID)
	if err != nil {
		return nil, err
	}

	result := &dto.TeacherSimilarityListResponse{
		Items: []dto.TeacherSimilarityItem{},
		Page:  page,
		Limit: limit,
	}
	if len(answers) < 2 {
		return result, nil
	}

	answerByID := make(map[int64]repository.SimilarityAnswerRow, len(answers))
	answerIDs := make([]int64, 0, len(answers))
	questionOrder := make([]int64, 0, len(answers))
	answersByQuestion := make(map[int64][]repository.SimilarityAnswerRow, len(answers))
	for _, answer := range answers {
		answerByID[answer.AnswerID] = answer
		answerIDs = append(answerIDs, answer.AnswerID)
		if _, seen := answersByQuestion[answer.QuestionID]; !seen {
			questionOrder = append(questionOrder, answer.QuestionID)
		}
		answersByQuestion[answer.QuestionID] = append(answersByQuestion[answer.QuestionID], answer)
	}

	cached, err := s.repo.ListCachedSimilarities(answerIDs)
	if err != nil {
		return nil, err
	}
	cachedByPair := make(map[similarityPairKey]model.SimilarityResult, len(cached))
	for _, row := range cached {
		cachedByPair[similarityPairKey{a: row.AnswerIDA, b: row.AnswerIDB}] = row
	}

	pasteByAnswer, pasteBySubmission, err := s.loadPasteTexts(assignmentID)
	if err != nil {
		return nil, err
	}

	high, medium := similarityThresholds(detail.Assignment)
	now := s.now()
	pending := make([]model.SimilarityResult, 0)

	for _, currentQuestionID := range questionOrder {
		rows := answersByQuestion[currentQuestionID]
		for i := 0; i < len(rows)-1; i++ {
			for j := i + 1; j < len(rows); j++ {
				answerA, answerB := rows[i], rows[j]
				// Repository sudah mengecualikan soal short; penjagaan di sini
				// membuat aturan itu tetap berlaku bila sumber data berubah.
				if answerA.QuestionType == "short" || answerB.QuestionType == "short" {
					continue
				}
				if answerA.StudentID == answerB.StudentID {
					continue
				}

				pair := similarityPairKey{a: answerA.AnswerID, b: answerB.AnswerID}
				if pair.a > pair.b {
					pair.a, pair.b = pair.b, pair.a
				}

				if cachedRow, ok := cachedByPair[pair]; ok && cachedRow.UpdatedAt.After(latestUpdatedAt(answerA, answerB)) {
					continue
				}

				pending = append(pending, s.buildSimilarityResult(answerA, answerB, high, medium, pasteByAnswer, pasteBySubmission, now))
			}
		}
	}

	if len(pending) > 0 {
		if err := s.repo.UpsertSimilarities(pending); err != nil {
			return nil, err
		}
	}

	// Baca ulang cache supaya result_id dan hasil hitung terbaru selalu
	// konsisten dengan yang tersimpan.
	cached, err = s.repo.ListCachedSimilarities(answerIDs)
	if err != nil {
		return nil, err
	}

	items := make([]dto.TeacherSimilarityItem, 0, len(cached))
	for _, row := range cached {
		if _, ok := answerByID[row.AnswerIDA]; !ok {
			continue
		}
		answerB, ok := answerByID[row.AnswerIDB]
		if !ok || answerB.QuestionID != row.QuestionID {
			continue
		}
		// Pasangan di bawah ambang hanya tampil bila ada tempelan identik.
		if !row.PasteIdentical && row.Score*100+similarityScoreEpsilon < medium {
			continue
		}

		answerA := answerByID[row.AnswerIDA]
		items = append(items, dto.TeacherSimilarityItem{
			ResultID:       row.ID,
			QuestionID:     row.QuestionID,
			QuestionPrompt: answerA.QuestionPrompt,
			StudentA: dto.TeacherSimilarityStudent{
				ID:   answerA.StudentID,
				Name: answerA.StudentName,
			},
			StudentB: dto.TeacherSimilarityStudent{
				ID:   answerB.StudentID,
				Name: answerB.StudentName,
			},
			AnswerIDA:      row.AnswerIDA,
			AnswerIDB:      row.AnswerIDB,
			Score:          row.Score,
			Level:          row.Level,
			PasteIdentical: row.PasteIdentical,
			MatchedParts:   decodeMatchedParts(row.MatchedParts),
		})
	}

	// Tempelan identik adalah indikator lebih kuat, jadi tampil lebih dulu;
	// sisanya diurutkan dari skor tertinggi.
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].PasteIdentical != items[j].PasteIdentical {
			return items[i].PasteIdentical
		}
		if items[i].Score != items[j].Score {
			return items[i].Score > items[j].Score
		}
		if items[i].AnswerIDA != items[j].AnswerIDA {
			return items[i].AnswerIDA < items[j].AnswerIDA
		}
		return items[i].AnswerIDB < items[j].AnswerIDB
	})

	result.Total = int64(len(items))
	start := (page - 1) * limit
	if start >= len(items) {
		return result, nil
	}
	end := start + limit
	if end > len(items) {
		end = len(items)
	}
	result.Items = items[start:end]
	return result, nil
}

func (s *teacherSimilarityService) buildSimilarityResult(
	answerA, answerB repository.SimilarityAnswerRow,
	high, medium float64,
	pasteByAnswer, pasteBySubmission map[int64]map[string]struct{},
	now time.Time,
) model.SimilarityResult {
	answerIDA, answerIDB := answerA.AnswerID, answerB.AnswerID
	if answerIDA > answerIDB {
		answerIDA, answerIDB = answerIDB, answerIDA
	}

	score := similarity.Score(answerA.Content, answerB.Content)
	parts := similarity.MatchedParts(answerA.Content, answerB.Content)
	matchedParts, _ := json.Marshal(matchedPartsDTO(parts))

	return model.SimilarityResult{
		AnswerIDA:      answerIDA,
		AnswerIDB:      answerIDB,
		QuestionID:     answerA.QuestionID,
		Score:          score,
		Level:          similarityLevel(score, high, medium),
		PasteIdentical: sharesIdenticalPaste(answerA, answerB, pasteByAnswer, pasteBySubmission),
		MatchedParts:   matchedParts,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

// loadPasteTexts mengumpulkan teks paste/drop yang sudah dinormalisasi dan
// cukup panjang, dikelompokkan per jawaban dan per submission untuk event
// sesi yang tidak membawa answer_id.
func (s *teacherSimilarityService) loadPasteTexts(assignmentID int64) (map[int64]map[string]struct{}, map[int64]map[string]struct{}, error) {
	events, err := s.repo.ListSimilarityPasteEvents(assignmentID)
	if err != nil {
		return nil, nil, err
	}

	byAnswer := make(map[int64]map[string]struct{})
	bySubmission := make(map[int64]map[string]struct{})
	for _, event := range events {
		text := similarity.Normalize(similarity.PayloadText(event.Payload))
		if !similarity.IsIdenticalPasteText(text) {
			continue
		}

		target := bySubmission
		key := event.SubmissionID
		if event.AnswerID != nil {
			target = byAnswer
			key = *event.AnswerID
		}
		if target[key] == nil {
			target[key] = make(map[string]struct{})
		}
		target[key][text] = struct{}{}
	}

	return byAnswer, bySubmission, nil
}

func sharesIdenticalPaste(
	answerA, answerB repository.SimilarityAnswerRow,
	pasteByAnswer, pasteBySubmission map[int64]map[string]struct{},
) bool {
	textsA := collectPasteTexts(answerA, pasteByAnswer, pasteBySubmission)
	if len(textsA) == 0 {
		return false
	}
	textsB := collectPasteTexts(answerB, pasteByAnswer, pasteBySubmission)
	for text := range textsA {
		if _, ok := textsB[text]; ok {
			return true
		}
	}
	return false
}

func collectPasteTexts(
	answer repository.SimilarityAnswerRow,
	pasteByAnswer, pasteBySubmission map[int64]map[string]struct{},
) map[string]struct{} {
	texts := make(map[string]struct{})
	for text := range pasteByAnswer[answer.AnswerID] {
		texts[text] = struct{}{}
	}
	for text := range pasteBySubmission[answer.SubmissionID] {
		texts[text] = struct{}{}
	}
	return texts
}

func latestUpdatedAt(answerA, answerB repository.SimilarityAnswerRow) time.Time {
	if answerB.AnswerUpdatedAt.After(answerA.AnswerUpdatedAt) {
		return answerB.AnswerUpdatedAt
	}
	return answerA.AnswerUpdatedAt
}

func similarityThresholds(assignment model.Assignment) (high, medium float64) {
	high, medium = assignment.SimilarityHigh, assignment.SimilarityMedium
	if high <= 0 || medium <= 0 || high <= medium {
		return fallbackSimilarityHigh, fallbackSimilarityMedium
	}
	return high, medium
}

func similarityLevel(score, high, medium float64) string {
	percent := score * 100
	switch {
	case percent+similarityScoreEpsilon >= high:
		return "tinggi"
	case percent+similarityScoreEpsilon >= medium:
		return "sedang"
	default:
		return "rendah"
	}
}

func matchedPartsDTO(parts []string) []dto.TeacherSimilarityMatchedPart {
	result := make([]dto.TeacherSimilarityMatchedPart, len(parts))
	for i, part := range parts {
		result[i] = dto.TeacherSimilarityMatchedPart{Text: part}
	}
	return result
}

func decodeMatchedParts(raw json.RawMessage) []dto.TeacherSimilarityMatchedPart {
	parts := make([]dto.TeacherSimilarityMatchedPart, 0)
	if len(raw) == 0 {
		return parts
	}
	if err := json.Unmarshal(raw, &parts); err != nil {
		return []dto.TeacherSimilarityMatchedPart{}
	}
	return parts
}
