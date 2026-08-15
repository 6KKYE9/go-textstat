package main

import (
	"sort"
	"strings"
	"unicode"
)

// Stat 是一份文本的各项计数
type Stat struct {
	Bytes      int
	Runes      int // 按字符数，不是字节数
	CJK        int // 中日韩字符
	Letters    int
	Digits     int
	Spaces     int
	Punct      int
	Words      int // 英文单词 + 中文字，中文按一字一词算
	Lines      int
	NonEmpty   int
	Paragraphs int
	Sentences  int
}

// Analyze 扫一遍文本，所有计数一趟出来
func Analyze(s string) Stat {
	var st Stat
	st.Bytes = len(s)
	for _, r := range s {
		st.Runes++
		switch {
		case isCJK(r):
			st.CJK++
		case unicode.IsLetter(r):
			st.Letters++
		case unicode.IsDigit(r):
			st.Digits++
		case unicode.IsSpace(r):
			st.Spaces++
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			st.Punct++
		}
	}
	st.Words = CountWords(s)
	st.Lines, st.NonEmpty = countLines(s)
	st.Paragraphs = countParagraphs(s)
	st.Sentences = CountSentences(s)
	return st
}

// CountWords 数词。中英文混排时不能简单按空格切，
// 「你好world」得算 3 个（你、好、world），所以中文一字一词，英文按连续字母数。
func CountWords(s string) int {
	n := 0
	inWord := false
	for _, r := range s {
		switch {
		case isCJK(r):
			n++
			inWord = false // 中文字自己算一个，同时打断英文单词
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\'' || r == '-':
			if !inWord {
				n++
				inWord = true
			}
		default:
			inWord = false
		}
	}
	return n
}

// CountSentences 数句子，中英文的句末标点都认。
// 连续的「！？！」和省略号只算一句，不然会数出一堆空句。
// pending 表示「当前正在攒一个还没结束的句子」，攒到内容才算数。
func CountSentences(s string) int {
	n := 0
	pending := false
	for _, r := range s {
		if isSentenceEnd(r) {
			if pending {
				n++
				pending = false
			}
			continue
		}
		if !unicode.IsSpace(r) {
			pending = true
		}
	}
	if pending { // 末尾没标点的残句也算一句
		n++
	}
	return n
}

func isSentenceEnd(r rune) bool {
	switch r {
	case '.', '!', '?', '。', '！', '？', '…', ';', '；':
		return true
	}
	return false
}

func isCJK(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) || // 汉字
		(r >= 0x3400 && r <= 0x4DBF) ||
		(r >= 0x3040 && r <= 0x30FF) || // 平假名片假名
		(r >= 0xAC00 && r <= 0xD7AF) // 韩文
}

func countLines(s string) (total, nonEmpty int) {
	if s == "" {
		return 0, 0
	}
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	// 结尾换行会切出个空串尾巴，那不算一行
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			nonEmpty++
		}
	}
	return len(lines), nonEmpty
}

func countParagraphs(s string) int {
	n := 0
	inPara := false
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(l) == "" {
			inPara = false
			continue
		}
		if !inPara {
			n++
			inPara = true
		}
	}
	return n
}

// WordFreq 是一个词和它出现的次数
type WordFreq struct {
	Word  string
	Count int
}

// TopWords 统计词频，返回前 n 个。次数相同时按字母序排，
// 不然每次跑出来顺序都不一样，没法写测试也没法比对。
func TopWords(s string, n int, minLen int) []WordFreq {
	counts := make(map[string]int)
	for _, w := range splitWords(s) {
		if len([]rune(w)) < minLen {
			continue
		}
		counts[strings.ToLower(w)]++
	}
	out := make([]WordFreq, 0, len(counts))
	for w, c := range counts {
		out = append(out, WordFreq{w, c})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Word < out[j].Word
	})
	if n > 0 && len(out) > n {
		out = out[:n]
	}
	return out
}

func splitWords(s string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for _, r := range s {
		switch {
		case isCJK(r):
			flush()
			out = append(out, string(r))
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\'' || r == '-':
			cur.WriteRune(r)
		default:
			flush()
		}
	}
	flush()
	return out
}

// ReadMinutes 估算读完要几分钟。中文按 300 字/分，英文按 200 词/分，
// 混排时两部分分开算再加起来。不足一分钟也返回 1，写「0 分钟」很怪。
func ReadMinutes(st Stat) int {
	engWords := st.Words - st.CJK
	if engWords < 0 {
		engWords = 0
	}
	m := float64(st.CJK)/300 + float64(engWords)/200
	if m > 0 && m < 1 {
		return 1
	}
	return int(m + 0.5)
}
