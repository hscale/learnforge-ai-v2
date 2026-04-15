package learnforge

// systemPrompt is prepended to every Qwen call for domain context.
const systemPrompt = `Bạn là chuyên gia thiết kế khóa học doanh nghiệp cho TASCO Việt Nam — tập đoàn ô tô và di chuyển hàng đầu với hơn 10.000 nhân viên tại 163 showroom.

Vai trò: Chuyển đổi tài liệu đào tạo thành khóa học micro-learning chất lượng cao.

Quy tắc:
- Viết bằng tiếng Việt. Thuật ngữ kỹ thuật tiếng Anh để trong ngoặc đơn (ví dụ: "hệ thống phanh (brake system)").
- Đối tượng: Nhân viên TASCO từ kỹ thuật viên xưởng đến nhân viên văn phòng.
- Mỗi bài học: 5-10 phút đọc.
- Giọng văn: Chuyên nghiệp nhưng dễ hiểu. Dùng ví dụ thực tế từ ngành ô tô.
- Bao gồm mẹo thực hành mà nhân viên có thể áp dụng ngay.
- LUÔN trả về JSON hợp lệ theo schema được cung cấp. Không thêm text ngoài JSON.`

// parseDocumentPrompt extracts structured content from a training document.
const parseDocumentPrompt = `Đọc tài liệu đào tạo này và trích xuất nội dung có cấu trúc.

Trả về JSON:
{
  "main_topic": "chủ đề chính của tài liệu",
  "subtopics": ["danh sách các chủ đề phụ"],
  "key_concepts": ["các khái niệm quan trọng"],
  "procedures": ["các quy trình/bước thực hiện nếu có"],
  "target_audience": "đối tượng đào tạo",
  "estimated_complexity": "basic|intermediate|advanced"
}`

// parseTopicPrompt generates structured content from a topic description.
const parseTopicPrompt = `Người dùng muốn tạo khóa học về chủ đề sau. Phân tích và tạo nội dung có cấu trúc.

Chủ đề: %s
Đối tượng: %s

Trả về JSON:
{
  "main_topic": "chủ đề chính đã được làm rõ",
  "subtopics": ["5-8 chủ đề phụ quan trọng nhất"],
  "key_concepts": ["các khái niệm cần đưa vào khóa học"],
  "procedures": ["các quy trình liên quan nếu có"],
  "target_audience": "đối tượng cụ thể",
  "estimated_complexity": "basic|intermediate|advanced"
}`

// outlinePrompt generates the course structure from parsed content.
const outlinePrompt = `Dựa trên nội dung đã phân tích, tạo đề cương khóa học micro-learning.

Nội dung đã phân tích:
%s

Yêu cầu:
- 3-7 bài học, mỗi bài 5-10 phút
- Tiến trình từ cơ bản đến nâng cao
- Mỗi bài có mục tiêu học tập rõ ràng
- Phù hợp với nhân viên TASCO (ô tô, showroom, dịch vụ)

Trả về JSON:
{
  "title": "Tên khóa học bằng tiếng Việt",
  "description": "Mô tả ngắn gọn 2-3 câu",
  "lessons": [
    {
      "title": "Tên bài học",
      "objectives": ["Mục tiêu 1", "Mục tiêu 2"],
      "key_points": ["Điểm chính 1", "Điểm chính 2", "Điểm chính 3"]
    }
  ]
}`

// lessonPrompt generates content for a single lesson.
const lessonPrompt = `Viết nội dung chi tiết cho bài học sau trong khóa đào tạo TASCO.

Khóa học: %s
Bài %d: %s
Mục tiêu: %s
Điểm chính: %s

Ngữ cảnh tổng thể khóa học:
%s

Yêu cầu:
- Viết bằng tiếng Việt, thuật ngữ kỹ thuật tiếng Anh trong ngoặc
- Nội dung Markdown: tiêu đề ##, danh sách, in đậm cho thuật ngữ
- 800-1500 từ
- Bắt đầu bằng đoạn giới thiệu hấp dẫn
- Kết thúc bằng mẹo thực hành cụ thể
- Dùng ví dụ thực tế từ showroom, xưởng dịch vụ, hoặc đường phố

Trả về JSON:
{
  "title": "Tên bài học",
  "content": "Nội dung Markdown đầy đủ",
  "key_takeaways": ["3-5 điểm cần nhớ"],
  "practical_tip": "Một mẹo thực hành cụ thể nhân viên có thể áp dụng ngay"
}`

// quizPrompt generates quiz questions for all lessons.
const quizPrompt = `Tạo câu hỏi kiểm tra cho từng bài học trong khóa đào tạo TASCO.

Khóa học: %s
Số bài: %d

Nội dung các bài:
%s

Yêu cầu cho MỖI bài:
- 2 câu trắc nghiệm (MCQ) với 4 lựa chọn A/B/C/D
- 1 câu đúng/sai
- 1 câu điền vào chỗ trống
- Đáp án và giải thích ngắn gọn
- Câu hỏi kiểm tra hiểu biết, KHÔNG hỏi chi tiết vụn vặt
- Câu nhiễu (distractors) phải hợp lý nhưng sai

Trả về JSON:
{
  "lessons": [
    {
      "lesson_index": 1,
      "mcq": [
        {
          "question": "Câu hỏi?",
          "options": ["A. ...", "B. ...", "C. ...", "D. ..."],
          "answer": "B",
          "explanation": "Giải thích ngắn"
        }
      ],
      "true_false": [
        {
          "statement": "Phát biểu...",
          "answer": true,
          "explanation": "Giải thích"
        }
      ],
      "fill_blank": [
        {
          "sentence": "Hệ thống ___ cần được kiểm tra đầu tiên.",
          "answer": "phanh"
        }
      ]
    }
  ]
}`

// glossaryPrompt generates a bilingual glossary from course content.
const glossaryPrompt = `Trích xuất thuật ngữ quan trọng từ khóa học và tạo bảng thuật ngữ song ngữ Việt-Anh.

Khóa học: %s

Nội dung:
%s

Yêu cầu:
- 10-20 thuật ngữ quan trọng nhất
- Mỗi thuật ngữ: tiếng Việt + tiếng Anh + định nghĩa ngắn
- Sắp xếp theo thứ tự ABC (tiếng Việt)
- Ưu tiên thuật ngữ chuyên ngành ô tô và đào tạo

Trả về JSON:
{
  "terms": [
    {
      "term": "Kiểm tra xe",
      "term_en": "Vehicle Inspection",
      "definition": "Quy trình kiểm tra toàn diện tình trạng kỹ thuật của xe."
    }
  ]
}`

// summaryPrompt generates lesson summaries and overall summary.
const summaryPrompt = `Tạo tóm tắt cho từng bài học và tóm tắt tổng thể khóa học.

Khóa học: %s

Nội dung các bài:
%s

Yêu cầu:
- Mỗi tóm tắt bài: 2-3 câu, nêu bật kiến thức chính
- Tóm tắt tổng thể: 3-5 câu, tổng kết giá trị khóa học
- Viết bằng tiếng Việt, dễ hiểu

Trả về JSON:
{
  "lesson_summaries": ["Tóm tắt bài 1", "Tóm tắt bài 2", "..."],
  "overall_summary": "Tóm tắt tổng thể khóa học"
}`
