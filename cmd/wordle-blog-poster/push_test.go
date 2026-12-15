package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ulfhedinn-dev/wordle-solver/internal/types"
)

// stubAPIs points githubAPIBase and anthropicAPI at the given handlers for the test.
func stubAPIs(t *testing.T, github, anthropic http.HandlerFunc) {
	t.Helper()
	oldGH, oldAN := githubAPIBase, anthropicAPI
	if github != nil {
		srv := httptest.NewServer(github)
		t.Cleanup(srv.Close)
		githubAPIBase = srv.URL
	}
	if anthropic != nil {
		srv := httptest.NewServer(anthropic)
		t.Cleanup(srv.Close)
		anthropicAPI = srv.URL
	}
	t.Cleanup(func() { githubAPIBase, anthropicAPI = oldGH, oldAN })
}

const samplePost = "---\nlayout: post\ntitle: \"Wordle #1234 — CRUSH (3/6)\"\nword: CRUSH\n---\n\nbody\n"

func TestPushToGitHub(t *testing.T) {
	var gotPath, gotAuth, gotMethod string
	var gotBody githubCreateFileRequest
	stubAPIs(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotAuth, gotMethod = r.URL.Path, r.Header.Get("Authorization"), r.Method
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decoding request: %v", err)
		}
		w.WriteHeader(http.StatusCreated)
	}, nil)

	if err := pushToGitHub("tok", "_posts/2026-06-01-wordle-1234.md", samplePost); err != nil {
		t.Fatalf("pushToGitHub: %v", err)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %s, want PUT", gotMethod)
	}
	if want := "/repos/ulfhedinn-dev/wordle-blog/contents/_posts/2026-06-01-wordle-1234.md"; gotPath != want {
		t.Errorf("path = %q, want %q", gotPath, want)
	}
	if gotAuth != "Bearer tok" {
		t.Errorf("Authorization = %q", gotAuth)
	}
	if gotBody.Branch != "main" {
		t.Errorf("branch = %q, want main", gotBody.Branch)
	}
	if want := "feat: Wordle #1234 — CRUSH (3/6)"; gotBody.Message != want {
		t.Errorf("commit message = %q, want %q", gotBody.Message, want)
	}
	decoded, err := base64.StdEncoding.DecodeString(gotBody.Content)
	if err != nil || string(decoded) != samplePost {
		t.Errorf("content not base64 of post: %v %q", err, decoded)
	}
}

func TestPushToGitHubRejected(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"422 already exists", http.StatusUnprocessableEntity, `{"message":"Invalid request. \"sha\" wasn't supplied."}`},
		{"401 bad token", http.StatusUnauthorized, `{"message":"Bad credentials"}`},
		// The API returns 200 when it updates an existing file; the poster only accepts 201.
		{"200 treated as failure", http.StatusOK, `{}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stubAPIs(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			}, nil)
			err := pushToGitHub("tok", "_posts/x.md", samplePost)
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), "status") || !strings.Contains(err.Error(), tt.body) {
				t.Errorf("error should carry status and response body, got %v", err)
			}
		})
	}
}

func TestPushToGitHubUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	githubAPIBase = srv.URL
	srv.Close() // connection refused
	t.Cleanup(func() { githubAPIBase = "https://api.github.com" })
	if err := pushToGitHub("tok", "_posts/x.md", samplePost); err == nil {
		t.Fatal("expected error for unreachable API")
	}
}

var sampleGuesses = []types.RoundOutput{
	{Guess: "SALET", Feedback: "Y...."},
	{Guess: "CRUSH", Feedback: "GGGGG"},
}

func TestGenerateBlogBody(t *testing.T) {
	var gotKey, gotVersion string
	var gotReq anthropicRequest
	stubAPIs(t, nil, func(w http.ResponseWriter, r *http.Request) {
		gotKey, gotVersion = r.Header.Get("x-api-key"), r.Header.Get("anthropic-version")
		_ = json.NewDecoder(r.Body).Decode(&gotReq)
		_, _ = io.WriteString(w, `{"content":[{"type":"text","text":"  Hello blog.\n"}]}`)
	})

	got, err := generateBlogBody("key", "CRUSH", true, 2, sampleGuesses)
	if err != nil {
		t.Fatalf("generateBlogBody: %v", err)
	}
	if got != "Hello blog." {
		t.Errorf("body = %q, want trimmed text", got)
	}
	if gotKey != "key" || gotVersion != "2023-06-01" {
		t.Errorf("headers: key=%q version=%q", gotKey, gotVersion)
	}
	if gotReq.Model != modelName || len(gotReq.Messages) != 1 {
		t.Fatalf("request = %+v", gotReq)
	}
	prompt := gotReq.Messages[0].Content
	for _, want := range []string{"CRUSH", "solved in 2/6", "SALET 🟨⬛⬛⬛⬛", "CRUSH 🟩🟩🟩🟩🟩"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt missing %q:\n%s", want, prompt)
		}
	}
}

func TestGenerateBlogBodyFailedSolve(t *testing.T) {
	var gotReq anthropicRequest
	stubAPIs(t, nil, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotReq)
		_, _ = io.WriteString(w, `{"content":[{"type":"text","text":"ok"}]}`)
	})
	if _, err := generateBlogBody("key", "CRUSH", false, 6, sampleGuesses); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotReq.Messages[0].Content, "failed (X/6)") {
		t.Errorf("prompt should say failed: %s", gotReq.Messages[0].Content)
	}
}

func TestGenerateBlogBodyErrors(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{"api error", http.StatusTooManyRequests, `{"error":"rate limited"}`, "status 429"},
		{"empty content", http.StatusOK, `{"content":[]}`, "no content"},
		{"bad json", http.StatusOK, `not json`, "decoding response"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stubAPIs(t, nil, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			})
			_, err := generateBlogBody("key", "CRUSH", true, 2, sampleGuesses)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("err = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}

const guessesArg = `[{"guess":"SALET","feedback":"Y...."},{"guess":"CRUSH","feedback":"GGGGG"}]`

func TestRunDryRun(t *testing.T) {
	// Dry run must not need tokens and must not touch the network.
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("ANTHROPIC_API_KEY", "")
	stubAPIs(t,
		func(http.ResponseWriter, *http.Request) { t.Error("dry run called GitHub") },
		func(http.ResponseWriter, *http.Request) { t.Error("dry run called Anthropic") })

	var out bytes.Buffer
	err := run([]string{
		"--dry-run", "--word", "CRUSH", "--number", "1234", "--solved",
		"--date", "2026-06-01", "--guesses-json", guessesArg,
	}, &out)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	for _, want := range []string{
		"layout: post",
		"date: 2026-06-01 07:00:00 -0700",
		"wordle_number: 1234",
		"solved: true",
		"guesses: 2",
		"Blog post body would be generated",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output missing %q:\n%s", want, out.String())
		}
	}
}

func TestRunPublishes(t *testing.T) {
	var gotPath string
	stubAPIs(t,
		func(w http.ResponseWriter, r *http.Request) { gotPath = r.URL.Path; w.WriteHeader(http.StatusCreated) },
		func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, `{"content":[{"type":"text","text":"Generated."}]}`)
		})

	var out bytes.Buffer
	err := run([]string{
		"--word", "CRUSH", "--number", "1234", "--solved", "--date", "2026-06-01",
		"--guesses-json", guessesArg, "--github-token", "g", "--anthropic-key", "a",
	}, &out)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if want := "/repos/ulfhedinn-dev/wordle-blog/contents/_posts/2026-06-01-wordle-1234.md"; gotPath != want {
		t.Errorf("pushed to %q, want %q", gotPath, want)
	}
	if !strings.Contains(out.String(), "Post published") {
		t.Errorf("output = %q", out.String())
	}
}

func TestRunPropagatesPushFailure(t *testing.T) {
	stubAPIs(t,
		func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnprocessableEntity) },
		func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, `{"content":[{"type":"text","text":"Generated."}]}`)
		})
	err := run([]string{
		"--word", "CRUSH", "--number", "1234", "--solved", "--date", "2026-06-01",
		"--guesses-json", guessesArg, "--github-token", "g", "--anthropic-key", "a",
	}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "pushing to GitHub") {
		t.Errorf("err = %v, want pushing to GitHub failure", err)
	}
}

func TestRunValidation(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("ANTHROPIC_API_KEY", "")
	base := []string{"--word", "CRUSH", "--number", "1234", "--guesses-json", guessesArg}
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"missing word", []string{"--number", "1", "--guesses-json", guessesArg, "--dry-run"}, "--word is required"},
		{"missing number", []string{"--word", "A", "--guesses-json", guessesArg, "--dry-run"}, "--number is required"},
		{"missing guesses", []string{"--word", "A", "--number", "1", "--dry-run"}, "--guesses-json is required"},
		{"missing github token", base, "GITHUB_TOKEN"},
		{"missing anthropic key", append([]string{"--github-token", "g"}, base...), "ANTHROPIC_API_KEY"},
		{"bad guesses json", []string{"--word", "A", "--number", "1", "--guesses-json", "{", "--dry-run"}, "parsing guesses JSON"},
		{"bad date", append([]string{"--dry-run", "--date", "June 1"}, base...), "parsing date"},
		{"unknown flag", []string{"--nope"}, "flag provided but not defined"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := run(tt.args, io.Discard)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("err = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestDefaultPostDateUsesPacificNotHost(t *testing.T) {
	tests := []struct {
		now  time.Time
		want string
	}{
		// 03:00 UTC on the 2nd is still the 1st in Pacific (PDT and PST).
		{time.Date(2026, 6, 2, 3, 0, 0, 0, time.UTC), "2026-06-01"},
		{time.Date(2026, 12, 2, 3, 0, 0, 0, time.UTC), "2026-12-01"},
		// Same instant expressed in a far-east host zone must not change the answer.
		{time.Date(2026, 6, 2, 12, 0, 0, 0, time.FixedZone("NZST", 12*3600)), "2026-06-01"},
		{time.Date(2026, 6, 2, 15, 0, 0, 0, time.UTC), "2026-06-02"},
	}
	for _, tt := range tests {
		if got := defaultPostDate(tt.now); got != tt.want {
			t.Errorf("defaultPostDate(%s) = %s, want %s", tt.now, got, tt.want)
		}
	}
}
