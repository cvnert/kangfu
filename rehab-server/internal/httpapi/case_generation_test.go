package httpapi

import "testing"

func TestCaseTeachingNotesStayPrivate(t *testing.T) {
	fields := map[string]any{"chief": "主诉", "educationQuestions": "患者：怎么练？",
		"referenceAnswer": "答案", "scoringPoints": "评分", "focus": "重点", "inquiryPoints": "问诊"}
	removeTeacherNotes(fields)
	if len(fields) != 2 || fields["chief"] == nil || fields["educationQuestions"] == nil {
		t.Fatal("unexpected student case content")
	}
}
