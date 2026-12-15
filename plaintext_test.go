package activecollab

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestPlainTextFromHTML(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "empty",
			body: "  ",
			want: "",
		},
		{
			name: "plain text without markup",
			body: "Synthetic comment",
			want: "Synthetic comment",
		},
		{
			name: "keeps paragraphs after an empty non-breaking paragraph",
			body: "<p>Thanks for the explanation &lt;3</p> <p> </p> <p>Please use the bank transfer  :)</p>",
			want: "Thanks for the explanation <3\n\nPlease use the bank transfer :)",
		},
		{
			name: "line breaks and lists",
			body: "<p>First line<br>second line</p><ul><li>one</li><li><strong>two</strong></li></ul>",
			want: "First line\nsecond line\n\n- one\n- two",
		},
		{
			name: "keeps link targets that differ from the text",
			body: `<p>See <a href="https://example.test/orders/1">order 1</a> and <a href="https://example.test/x">https://example.test/x</a></p>`,
			want: "See order 1 [https://example.test/orders/1] and https://example.test/x",
		},
		{
			name: "images and skipped scripts",
			body: `<p>Screenshot:</p><p><img src="https://example.test/a.png"></p><script>alert(1)</script><style>p{}</style>`,
			want: "Screenshot:\n\n[https://example.test/a.png]",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := PlainTextFromHTML(test.body); got != test.want {
				t.Fatalf("PlainTextFromHTML() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestDecodedBodiesReplaceTruncatedServerPlainText(t *testing.T) {
	body := `{
		"single": {
			"id": 22,
			"project_id": 7,
			"name": "Synthetic task",
			"body": "<p>Task intro</p><p> </p><p>Task details</p>",
			"body_plain_text": "Task intro"
		},
		"comments": [
			{
				"id": 41,
				"body": "<p>Thanks</p> <p> </p> <p>Use the bank transfer</p>",
				"body_plain_text": "Thanks"
			},
			{
				"id": 42,
				"body": "",
				"body_plain_text": "Server text kept when the body is empty"
			}
		]
	}`
	client, server := testClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	task, err := client.GetTask(context.Background(), TaskRef{ProjectID: 7, TaskID: 22})
	if err != nil {
		t.Fatal(err)
	}
	if task.BodyPlainText != "Task intro\n\nTask details" {
		t.Fatalf("task plain text = %q", task.BodyPlainText)
	}
	if len(task.Comments) != 2 {
		t.Fatalf("comments = %#v", task.Comments)
	}
	if task.Comments[0].BodyPlainText != "Thanks\n\nUse the bank transfer" {
		t.Fatalf("comment plain text = %q", task.Comments[0].BodyPlainText)
	}
	if task.Comments[1].BodyPlainText != "Server text kept when the body is empty" {
		t.Fatalf("empty-body comment plain text = %q", task.Comments[1].BodyPlainText)
	}
}

func TestCommentJSONRoundTripKeepsDerivedPlainText(t *testing.T) {
	var comment Comment
	if err := json.Unmarshal([]byte(`{"id":1,"body":"<p>a</p><p>b</p>","body_plain_text":"a"}`), &comment); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(comment)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["body_plain_text"] != "a\n\nb" {
		t.Fatalf("encoded body_plain_text = %#v", decoded["body_plain_text"])
	}
}
