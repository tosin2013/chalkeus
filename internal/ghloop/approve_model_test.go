package ghloop

import "testing"

// 052: `/approve retry model=<m>` answers the retry with a model; other suffixes stay wrong.
func TestApproveCommandModel(t *testing.T) {
	for in, want := range map[string][2]string{
		"/approve retry model=opencode-go/glm-5.4": {"/approve retry", "opencode-go/glm-5.4"},
		"/approve retry":                           {"/approve retry", ""},
		"/approve retry model=":                    {"/approve retry model=", ""},
		"/approve mode model=x/y":                  {"/approve mode model=x/y", ""},
		"/approve retry please":                    {"/approve retry please", ""},
	} {
		cmd, m := approveCommand(in)
		if cmd != want[0] || m != want[1] {
			t.Errorf("%q: got %q %q", in, cmd, m)
		}
	}
	comments := []Comment{{ID: 10, Author: "alice", Body: "/approve retry model=opencode-go/glm-5.4", CreatedAt: "t", UpdatedAt: "t"}}
	got, log := Evaluate(comments, 5, "retry", []string{"alice"}, "bot", func(string) string { return "write" })
	if got == nil || !log[0].Accepted {
		t.Fatalf("a retry with a model is a retry answer: %+v", log)
	}
	comments[0].Body = "/approve mode model=x/y"
	if got, _ := Evaluate(comments, 5, "mode", []string{"alice"}, "bot", func(string) string { return "write" }); got != nil {
		t.Fatal("a model on another step is not an answer")
	}
}
