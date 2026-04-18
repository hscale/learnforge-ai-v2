package learnforge

// courseWorkflowTemplate returns the DuraDX-style workflow definition
// for the course generation pipeline.
//
// This mirrors DuraDX workflow YAML but built inline for the MVP.
// Production version would be defined in DuraDX conductor and
// executed via the DuraDX API.
//
// Workflow:
//   trigger → parse(AI) → outline(AI) → review_outline(HUMAN)
//   → [approved] → lessons(AI×N parallel) → quizzes(AI) + glossary(AI) + summaries(AI)
//   → illustrations(AI) + audio(TTS)
//   → package → done
//   → [rejected] → revise_outline(AI) → review_outline(HUMAN) [loop]
func courseWorkflowTemplate() *WorkflowExecution {
	return &WorkflowExecution{
		WorkflowName: "course-generation-v1",
		Status:       "running",
		Nodes: []WorkflowNode{
			{ID: "trigger", Type: "trigger", Label: "Bắt đầu", Status: "completed",
				Position: NodePosition{X: 400, Y: 0}},
			{ID: "parse", Type: "ai.vision", Label: "Phân tích tài liệu (Qwen VL)", Status: "pending",
				Position: NodePosition{X: 400, Y: 80}},
			{ID: "outline", Type: "ai.generate", Label: "Tạo đề cương (Qwen)", Status: "pending",
				Position: NodePosition{X: 400, Y: 160}},
			{ID: "review_outline", Type: "human.review", Label: "Duyệt đề cương", Status: "pending",
				ActionRequired: true, ActionOptions: []string{"approve", "reject"},
				Position: NodePosition{X: 400, Y: 240}},
			{ID: "parallel_content", Type: "parallel", Label: "Tạo nội dung (song song)", Status: "pending",
				Position: NodePosition{X: 400, Y: 320}},
			{ID: "lessons", Type: "ai.generate", Label: "Tạo bài học (Qwen ×N)", Status: "pending",
				Position: NodePosition{X: 200, Y: 400}},
			{ID: "quizzes", Type: "ai.generate", Label: "Tạo câu hỏi (Qwen)", Status: "pending",
				Position: NodePosition{X: 400, Y: 480}},
			{ID: "glossary", Type: "ai.generate", Label: "Tạo thuật ngữ (Qwen)", Status: "pending",
				Position: NodePosition{X: 600, Y: 480}},
			{ID: "summaries", Type: "ai.generate", Label: "Tạo tóm tắt (Qwen)", Status: "pending",
				Position: NodePosition{X: 200, Y: 480}},
			{ID: "parallel_media", Type: "parallel", Label: "Tạo multimedia (song song)", Status: "pending",
				Position: NodePosition{X: 400, Y: 560}},
			{ID: "illustrations", Type: "ai.image", Label: "Hình minh họa (AI)", Status: "pending",
				Position: NodePosition{X: 200, Y: 640}},
			{ID: "audio", Type: "ai.tts", Label: "Audio bài giảng (AI)", Status: "pending",
				Position: NodePosition{X: 400, Y: 640}},
			{ID: "intro_video", Type: "ai.video", Label: "Video giới thiệu (AI)", Status: "pending",
				Position: NodePosition{X: 600, Y: 640}},
			{ID: "package", Type: "ai.generate", Label: "Đóng gói khóa học", Status: "pending",
				Position: NodePosition{X: 400, Y: 720}},
			{ID: "done", Type: "done", Label: "Hoàn thành", Status: "pending",
				Position: NodePosition{X: 400, Y: 800}},
		},
		Edges: []WorkflowEdge{
			{ID: "e1", Source: "trigger", Target: "parse"},
			{ID: "e2", Source: "parse", Target: "outline"},
			{ID: "e3", Source: "outline", Target: "review_outline"},
			{ID: "e4", Source: "review_outline", Target: "parallel_content", Label: "Duyệt"},
			{ID: "e5", Source: "parallel_content", Target: "lessons"},
			{ID: "e6", Source: "lessons", Target: "quizzes"},
			{ID: "e7", Source: "lessons", Target: "glossary"},
			{ID: "e8", Source: "lessons", Target: "summaries"},
			{ID: "e9", Source: "quizzes", Target: "parallel_media"},
			{ID: "e10", Source: "glossary", Target: "parallel_media"},
			{ID: "e11", Source: "summaries", Target: "parallel_media"},
			{ID: "e12", Source: "parallel_media", Target: "illustrations"},
			{ID: "e13", Source: "parallel_media", Target: "audio"},
			{ID: "e14", Source: "parallel_media", Target: "intro_video"},
			{ID: "e15", Source: "illustrations", Target: "package"},
			{ID: "e16", Source: "audio", Target: "package"},
			{ID: "e17", Source: "intro_video", Target: "package"},
			{ID: "e18", Source: "package", Target: "done"},
		},
	}
}

// setWorkflowNodeStatus updates a node's status in the workflow execution.
func setWorkflowNodeStatus(wf *WorkflowExecution, nodeID, status string) {
	if wf == nil {
		return
	}
	for i, n := range wf.Nodes {
		if n.ID == nodeID {
			wf.Nodes[i].Status = status
			if status == "running" || status == "waiting" {
				wf.CurrentNode = nodeID
			}
			return
		}
	}
}

// setWorkflowNodeResult updates a node's result message.
func setWorkflowNodeResult(wf *WorkflowExecution, nodeID, result string) {
	if wf == nil {
		return
	}
	for i, n := range wf.Nodes {
		if n.ID == nodeID {
			wf.Nodes[i].Result = result
			return
		}
	}
}
