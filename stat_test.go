package main

import "testing"

func TestCountWords(t *testing.T) {
	cases := map[string]int{
		"":                  0,
		"hello":             1,
		"hello world":       2,
		"  hello   world  ": 2,
		"你好":                2, // 中文一字一词
		"你好world":           3, // 中英紧贴也要切开
		"don't":             1, // 撇号不断词
		"well-known":        1, // 连字符不断词
		"a1 b2":             2,
		"hello, world!":     2,
		"你好，世界":             4,
		"line1\nline2":      2,
	}
	for in, want := range cases {
		if got := CountWords(in); got != want {
			t.Errorf("CountWords(%q) = %d，想要 %d", in, got, want)
		}
	}
}

func TestCountSentences(t *testing.T) {
	cases := map[string]int{
		"":                   0,
		"   ":                0,
		"Hello.":             1,
		"Hello":              1, // 没标点的残句也算
		"Hello. World.":      2,
		"Hello! World? Yes.": 3,
		"你好。世界。":             2,
		"什么？！":               1, // 连续标点算一句
		"等等……":               1, // 省略号不该数成三句
		"...":                0, // 光标点没内容，不算句
		"。。。":                0,
		"Hi. ... Bye.":       2, // 中间的孤立标点不产生空句
		"a.b.c":              3,
		"Hello.  ":           1, // 尾部空白不产生残句
	}
	for in, want := range cases {
		if got := CountSentences(in); got != want {
			t.Errorf("CountSentences(%q) = %d，想要 %d", in, got, want)
		}
	}
}

func TestAnalyze(t *testing.T) {
	st := Analyze("你好 world 123!\n\n第二段\n")
	if st.CJK != 5 { // 你好 + 第二段
		t.Errorf("CJK = %d，想要 5", st.CJK)
	}
	if st.Letters != 5 { // world
		t.Errorf("Letters = %d，想要 5", st.Letters)
	}
	if st.Digits != 3 {
		t.Errorf("Digits = %d，想要 3", st.Digits)
	}
	if st.Punct != 1 {
		t.Errorf("Punct = %d，想要 1", st.Punct)
	}
	if st.Lines != 3 { // 第一行、空行、第二段，结尾换行不算第四行
		t.Errorf("Lines = %d，想要 3", st.Lines)
	}
	if st.NonEmpty != 2 {
		t.Errorf("NonEmpty = %d，想要 2", st.NonEmpty)
	}
	if st.Paragraphs != 2 {
		t.Errorf("Paragraphs = %d，想要 2", st.Paragraphs)
	}
	if st.Bytes != len("你好 world 123!\n\n第二段\n") {
		t.Errorf("Bytes = %d", st.Bytes)
	}
}

func TestAnalyzeEmpty(t *testing.T) {
	st := Analyze("")
	if st.Lines != 0 || st.Words != 0 || st.Paragraphs != 0 || st.Runes != 0 {
		t.Errorf("空文本应该全是 0，得到 %+v", st)
	}
}

// 结尾的换行不该多算一行
func TestLinesTrailingNewline(t *testing.T) {
	cases := map[string]int{
		"a":          1,
		"a\n":        1,
		"a\nb":       2,
		"a\nb\n":     2,
		"a\n\n":      2,
		"\n":         1,
		"a\r\nb\r\n": 2, // CRLF 也要认
	}
	for in, want := range cases {
		st := Analyze(in)
		if st.Lines != want {
			t.Errorf("Analyze(%q).Lines = %d，想要 %d", in, st.Lines, want)
		}
	}
}

func TestTopWords(t *testing.T) {
	text := "go go go rust rust zig 你好 你好"
	got := TopWords(text, 3, 1)
	if len(got) != 3 {
		t.Fatalf("想要 3 个，得到 %d", len(got))
	}
	if got[0].Word != "go" || got[0].Count != 3 {
		t.Errorf("第一名: %+v", got[0])
	}
	if got[1].Word != "rust" || got[1].Count != 2 {
		t.Errorf("第二名: %+v", got[1])
	}
	// 次数相同的按字母序，保证结果稳定
	got = TopWords("bbb aaa ccc", 0, 1)
	if got[0].Word != "aaa" || got[1].Word != "bbb" || got[2].Word != "ccc" {
		t.Errorf("同频排序不稳: %+v", got)
	}
}

func TestTopWordsMinLen(t *testing.T) {
	got := TopWords("a bb ccc dddd", 0, 3)
	if len(got) != 2 {
		t.Fatalf("minlen=3 应该只剩 2 个，得到 %+v", got)
	}
	// 中文单字长度是 1，minlen 2 会被过滤掉
	if len(TopWords("你好世界", 0, 2)) != 0 {
		t.Error("单字中文在 minlen=2 下应被过滤")
	}
}

func TestTopWordsCaseFold(t *testing.T) {
	got := TopWords("Go go GO", 0, 1)
	if len(got) != 1 || got[0].Count != 3 {
		t.Errorf("大小写应该合并: %+v", got)
	}
}

func TestReadMinutes(t *testing.T) {
	// 一点点内容也得说 1 分钟，不能是 0
	if m := ReadMinutes(Analyze("hi")); m != 1 {
		t.Errorf("短文本 = %d，想要 1", m)
	}
	if m := ReadMinutes(Analyze("")); m != 0 {
		t.Errorf("空文本 = %d，想要 0", m)
	}
	// 600 个中文字按 300 字/分算是 2 分钟
	long := ""
	for i := 0; i < 600; i++ {
		long += "字"
	}
	if m := ReadMinutes(Analyze(long)); m != 2 {
		t.Errorf("600 字 = %d 分钟，想要 2", m)
	}
}
