package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	top := flag.Int("top", 0, "顺带列出词频前 N 名")
	minLen := flag.Int("minlen", 2, "词频统计忽略长度小于这个值的词")
	brief := flag.Bool("brief", false, "只输出一行核心数字")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "用法: textstat [选项] [文件...]")
		fmt.Fprintln(os.Stderr, "  不给文件就从标准输入读")
		flag.PrintDefaults()
	}
	flag.Parse()

	text, err := readAll(flag.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	st := Analyze(text)

	if *brief {
		fmt.Printf("%d 字符  %d 词  %d 行  %d 字节\n", st.Runes, st.Words, st.Lines, st.Bytes)
		return
	}

	rows := [][2]string{
		{"字节数", fmt.Sprint(st.Bytes)},
		{"字符数", fmt.Sprint(st.Runes)},
		{"中日韩字", fmt.Sprint(st.CJK)},
		{"字母", fmt.Sprint(st.Letters)},
		{"数字", fmt.Sprint(st.Digits)},
		{"标点符号", fmt.Sprint(st.Punct)},
		{"空白", fmt.Sprint(st.Spaces)},
		{"词数", fmt.Sprint(st.Words)},
		{"句数", fmt.Sprint(st.Sentences)},
		{"行数", fmt.Sprint(st.Lines)},
		{"非空行", fmt.Sprint(st.NonEmpty)},
		{"段落", fmt.Sprint(st.Paragraphs)},
		{"预计阅读", fmt.Sprintf("%d 分钟", ReadMinutes(st))},
	}
	for _, r := range rows {
		fmt.Printf("%s%s %s\n", r[0], pad(r[0], 10), r[1])
	}

	if *top > 0 {
		fmt.Println()
		fmt.Printf("词频前 %d:\n", *top)
		for i, w := range TopWords(text, *top, *minLen) {
			fmt.Printf("  %2d. %s%s %d\n", i+1, w.Word, pad(w.Word, 16), w.Count)
		}
	}
}

func readAll(paths []string) (string, error) {
	if len(paths) == 0 {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("读标准输入失败: %w", err)
		}
		return string(b), nil
	}
	var out []byte
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			return "", fmt.Errorf("读 %s 失败: %w", p, err)
		}
		out = append(out, b...)
		// 多个文件拼一起时补个换行，不然上个文件末尾和下个开头会粘成一行
		if len(b) > 0 && b[len(b)-1] != '\n' {
			out = append(out, '\n')
		}
	}
	return string(out), nil
}

// pad 中文占两格，按显示宽度补空格
func pad(s string, width int) string {
	w := 0
	for _, r := range s {
		if r > 127 {
			w += 2
		} else {
			w++
		}
	}
	if w >= width {
		return " "
	}
	out := make([]byte, width-w)
	for i := range out {
		out[i] = ' '
	}
	return string(out)
}
