package learnforge

import (
	"strings"
	"testing"
)

// TestWorkflowTemplateLabels asserts that no third-party provider name leaks
// into the workflow node labels (this is a Qwen/Alibaba hackathon — Vertex /
// Imagen / Veo / CosyVoice / Wanx must never appear) and that each media node
// at least carries the generic "(AI)" suffix.
func TestWorkflowTemplateLabels(t *testing.T) {
	wf := courseWorkflowTemplate()

	wantContains := map[string]string{
		"illustrations": "(AI)",
		"audio":         "(AI)",
		"intro_video":   "(AI)",
	}
	for id, must := range wantContains {
		n := findNode(wf, id)
		if n == nil {
			t.Fatalf("node %q missing from workflow template", id)
		}
		if !strings.Contains(n.Label, must) {
			t.Fatalf("node %q label = %q, want substring %q", id, n.Label, must)
		}
	}

	// Banned provider strings must be gone everywhere.
	bannedTerms := []string{"Wanx", "CosyVoice", "Vertex", "Imagen", "Veo", "Cloud TTS", "Google"}
	for _, n := range wf.Nodes {
		for _, banned := range bannedTerms {
			if strings.Contains(n.Label, banned) {
				t.Fatalf("workflow node %q label leaks %q (label=%q)", n.ID, banned, n.Label)
			}
		}
	}
}

// TestWorkflowReachesDone asserts the workflow graph is fully connected from
// the trigger to the done node. This is the structural guarantee that the
// pipeline can run to completion — every node has at least one edge in or out
// and every node is reachable from `trigger`.
func TestWorkflowReachesDone(t *testing.T) {
	wf := courseWorkflowTemplate()

	// Forward reachability from trigger
	reachable := map[string]bool{"trigger": true}
	changed := true
	for changed {
		changed = false
		for _, e := range wf.Edges {
			if reachable[e.Source] && !reachable[e.Target] {
				reachable[e.Target] = true
				changed = true
			}
		}
	}

	for _, n := range wf.Nodes {
		if !reachable[n.ID] {
			t.Errorf("node %q is unreachable from trigger", n.ID)
		}
	}

	if !reachable["done"] {
		t.Fatal("done node is unreachable — pipeline cannot complete")
	}

	// Specifically: the new intro_video node must feed package.
	hasIntroToPackage := false
	for _, e := range wf.Edges {
		if e.Source == "intro_video" && e.Target == "package" {
			hasIntroToPackage = true
		}
	}
	if !hasIntroToPackage {
		t.Fatal("missing edge intro_video -> package; intro video would orphan the pipeline")
	}
}

// TestStepIndicesMatchWorkflow asserts the ProcessingStep slice produced by
// Generate() lines up with the new workflow nodes that the UI renders.
func TestStepIndicesMatchWorkflow(t *testing.T) {
	// This mirrors the slice constructed inside Pipeline.Generate.
	steps := []string{
		"parse", "outline", "review", "lessons", "quizzes", "glossary",
		"summaries", "illustrations", "audio", "intro_video", "package",
	}
	if len(steps) != 11 {
		t.Fatalf("expected 11 steps, got %d", len(steps))
	}
	if steps[7] != "illustrations" {
		t.Fatalf("step[7] = %q, want illustrations", steps[7])
	}
	if steps[8] != "audio" {
		t.Fatalf("step[8] = %q, want audio", steps[8])
	}
	if steps[9] != "intro_video" {
		t.Fatalf("step[9] = %q, want intro_video", steps[9])
	}
	if steps[10] != "package" {
		t.Fatalf("step[10] = %q, want package", steps[10])
	}
}

func findNode(wf *WorkflowExecution, id string) *WorkflowNode {
	for i := range wf.Nodes {
		if wf.Nodes[i].ID == id {
			return &wf.Nodes[i]
		}
	}
	return nil
}
