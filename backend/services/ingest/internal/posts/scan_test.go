package posts

import (
	"bytes"
	"io"
	"reflect"
	"testing"
)

const sample = `<?xml version="1.0" encoding="utf-8"?>
<posts>
  <row Id="1" PostTypeId="1" CreationDate="2008-08-01T17:13:08.933" Body="&lt;p&gt;a &gt; b &lt;row fake=&quot;no&quot;/&gt;&lt;/p&gt;" OwnerUserId="87" AcceptedAnswerId="2" Tags="&lt;c#&gt;&lt;.net&gt;" />
  <row Id="2" PostTypeId="2" ParentId="1" CreationDate="2008-08-01T18:00:00.000" Body="answer" OwnerUserId="10" />
  <row Id="3" PostTypeId="1" CreationDate="2009-01-02T00:00:00.000" Body="x" Tags="&lt;c#&gt;&lt;go&gt;" />
</posts>
`

func TestScanQuestionsAndResume(t *testing.T) {
	src := []byte(sample)
	sc, err := NewScanner(bytes.NewReader(src), 0)
	if err != nil {
		t.Fatal(err)
	}
	first, end, err := sc.Next()
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != 1 || first.PostTypeID != 1 || first.Year != 2008 || !first.HasYear || first.OwnerUserID != 87 || !first.Accepted {
		t.Fatalf("first row: %+v", first)
	}
	if !reflect.DeepEqual(first.Tags, []string{"c#", ".net"}) {
		t.Fatalf("tags: %#v", first.Tags)
	}

	resumed, err := NewScanner(bytes.NewReader(src), end)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for {
		row, _, err := resumed.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, row.ID)
	}
	if !reflect.DeepEqual(ids, []int64{2, 3}) {
		t.Fatalf("resumed ids: %v", ids)
	}
}

func TestScanAllRows(t *testing.T) {
	sc, err := NewScanner(bytes.NewReader([]byte(sample)), 0)
	if err != nil {
		t.Fatal(err)
	}
	var got []int64
	for {
		row, _, err := sc.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, row.ID)
	}
	if !reflect.DeepEqual(got, []int64{1, 2, 3}) {
		t.Fatalf("ids: %v", got)
	}
}

func TestCaptureTextSkipsBodyUnlessSelected(t *testing.T) {
	sc, err := NewScanner(bytes.NewReader([]byte(sample)), 0)
	if err != nil {
		t.Fatal(err)
	}
	sc.CaptureText(func(row *Row) bool { return row.ID == 1 }, 100)
	first, _, err := sc.Next()
	if err != nil {
		t.Fatal(err)
	}
	if first.Text != "a > b" {
		t.Fatalf("captured text: %q", first.Text)
	}
	second, _, err := sc.Next()
	if err != nil {
		t.Fatal(err)
	}
	if second.Text != "" || second.Title != "" {
		t.Fatalf("unselected row kept text: %+v", second)
	}
}

func TestCaptureTextSeesIDAfterBody(t *testing.T) {
	const row = `<row Body="&lt;p&gt;How do I reverse a linked list without extra memory?&lt;/p&gt;" Id="9" PostTypeId="1" CreationDate="2010-01-01T00:00:00.000" Title="Reverse a list" />`
	sc, err := NewScanner(bytes.NewReader([]byte(row)), 0)
	if err != nil {
		t.Fatal(err)
	}
	sc.CaptureText(func(row *Row) bool { return row.ID == 9 && row.PostTypeID == 1 && row.HasYear }, 200)
	got, _, err := sc.Next()
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Reverse a list" || got.Text != "How do I reverse a linked list without extra memory?" {
		t.Fatalf("row text: title %q body %q", got.Title, got.Text)
	}
}
