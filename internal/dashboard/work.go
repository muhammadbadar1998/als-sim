package dashboard

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// WorkNames are the six trackers rendered by the Engineering tab.
var WorkNames = []string{
	"PLAN",
	"PROGRESS",
	"ISSUES",
	"OPTIMIZATIONS",
	"SIMPLIFICATIONS",
	"ABSTRACTIONS",
}

// WorkDoc is one parsed tracker document.
type WorkDoc struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	Raw        string `json:"raw"`
	HTML       string `json:"html"`
	Checkboxes int    `json:"checkboxes"`
	Done       int    `json:"done"`
	MTime      string `json:"mtime"`
	Err        string `json:"error,omitempty"`
}

// Milestone is one top-level PLAN checkbox.
type Milestone struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// WorkBundle is the /api/work response.
type WorkBundle struct {
	Files      map[string]WorkDoc `json:"files"`
	Milestones []Milestone        `json:"milestones"`
	Updated    string             `json:"updated"`
}

// ParseWorkDir reads and renders the six work documents from dir.
func ParseWorkDir(dir string) WorkBundle {
	bundle := WorkBundle{
		Files:   make(map[string]WorkDoc, len(WorkNames)),
		Updated: time.Now().UTC().Format(time.RFC3339),
	}
	for _, name := range WorkNames {
		doc := WorkDoc{Name: name}
		path := filepath.Join(dir, name+".md")
		doc.Path = path
		raw, err := os.ReadFile(path)
		if err != nil {
			doc.Err = fmt.Sprintf("read %s: %v", path, err)
			doc.HTML = `<p class="work-error">` + html.EscapeString(doc.Err) + `</p>`
			bundle.Files[name] = doc
			continue
		}
		doc.Raw = string(raw)
		doc.HTML, doc.Checkboxes, doc.Done = RenderMarkdown(doc.Raw)
		if st, statErr := os.Stat(path); statErr == nil {
			doc.MTime = st.ModTime().UTC().Format(time.RFC3339)
		}
		bundle.Files[name] = doc
	}
	if plan, ok := bundle.Files["PLAN"]; ok && plan.Err == "" {
		bundle.Milestones = ParseMilestones(plan.Raw)
	}
	return bundle
}

// ParseMilestones extracts top-level PLAN checkbox titles.
func ParseMilestones(md string) []Milestone {
	out := make([]Milestone, 0, 12)
	inCode := false
	for _, line := range strings.Split(md, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		done := false
		rest := ""
		switch {
		case strings.HasPrefix(trimmed, "- [ ]"):
			rest = strings.TrimSpace(trimmed[len("- [ ]"):])
		case strings.HasPrefix(trimmed, "- [x]"), strings.HasPrefix(trimmed, "- [X]"):
			done = true
			rest = strings.TrimSpace(trimmed[len("- [x]"):])
		default:
			continue
		}
		if !strings.Contains(rest, "**M") {
			continue
		}
		start := strings.Index(rest, "**")
		if start < 0 {
			continue
		}
		end := strings.Index(rest[start+2:], "**")
		if end < 0 {
			continue
		}
		title := strings.TrimSpace(rest[start+2 : start+2+end])
		out = append(out, Milestone{Title: title, Done: done})
	}
	return out
}

var (
	boldRe = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	codeRe = regexp.MustCompile("`([^`]+)`")
	linkRe = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
)

// RenderMarkdown converts the tracker Markdown subset to escaped HTML and
// returns checkbox totals.
func RenderMarkdown(md string) (string, int, int) {
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	var b strings.Builder
	checkboxes, done := 0, 0
	inCode := false
	inList := false
	inPara := false
	flushPara := func() {
		if inPara {
			b.WriteString("</p>\n")
			inPara = false
		}
	}
	closeList := func() {
		if inList {
			b.WriteString("</ul>\n")
			inList = false
		}
	}

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		if inCode {
			if strings.HasPrefix(trimmed, "```") {
				b.WriteString("</code></pre>\n")
				inCode = false
			} else {
				b.WriteString(html.EscapeString(line))
				b.WriteByte('\n')
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") {
			flushPara()
			closeList()
			b.WriteString("<pre><code>")
			inCode = true
			continue
		}
		if trimmed == "" {
			flushPara()
			closeList()
			continue
		}
		if strings.HasPrefix(trimmed, "|") {
			flushPara()
			closeList()
			table := []string{trimmed}
			for i+1 < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i+1]), "|") {
				i++
				table = append(table, strings.TrimSpace(lines[i]))
			}
			b.WriteString(renderTable(table))
			continue
		}
		if level, text, ok := heading(trimmed); ok {
			flushPara()
			closeList()
			fmt.Fprintf(&b, "<h%d>%s</h%d>\n", level, inline(text), level)
			continue
		}
		if item, isItem := listItem(trimmed); isItem {
			flushPara()
			if !inList {
				b.WriteString("<ul>\n")
				inList = true
			}
			if item.done != nil {
				checkboxes++
				checked := ""
				if *item.done {
					done++
					checked = " checked"
				}
				fmt.Fprintf(&b, `<li class="task"><input type="checkbox" disabled%s> %s</li>`+"\n", checked, inline(item.text))
			} else {
				fmt.Fprintf(&b, "<li>%s</li>\n", inline(item.text))
			}
			continue
		}
		flushPara()
		closeList()
		if !inPara {
			b.WriteString("<p>")
			inPara = true
		} else {
			b.WriteString("<br>")
		}
		b.WriteString(inline(trimmed))
	}
	if inCode {
		b.WriteString("</code></pre>\n")
	}
	flushPara()
	closeList()
	return b.String(), checkboxes, done
}

func heading(line string) (int, string, bool) {
	level := 0
	for level < len(line) && level < 6 && line[level] == '#' {
		level++
	}
	if level == 0 || level >= len(line) || line[level] != ' ' {
		return 0, "", false
	}
	return level, strings.TrimSpace(line[level+1:]), true
}

type listEntry struct {
	text string
	done *bool
}

func listItem(line string) (listEntry, bool) {
	switch {
	case strings.HasPrefix(line, "- [ ] "):
		v := false
		return listEntry{text: strings.TrimSpace(line[len("- [ ] "):]), done: &v}, true
	case strings.HasPrefix(line, "- [x] "), strings.HasPrefix(line, "- [X] "):
		v := true
		return listEntry{text: strings.TrimSpace(line[len("- [x] "):]), done: &v}, true
	case strings.HasPrefix(line, "- "):
		return listEntry{text: strings.TrimSpace(line[2:])}, true
	case strings.HasPrefix(line, "* "):
		return listEntry{text: strings.TrimSpace(line[2:])}, true
	default:
		return listEntry{}, false
	}
}

func renderTable(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	rows := make([][]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		line = strings.TrimPrefix(line, "|")
		line = strings.TrimSuffix(line, "|")
		parts := strings.Split(line, "|")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		rows = append(rows, parts)
	}
	if len(rows) > 1 && isSeparator(rows[1]) {
		rows = append(rows[:1], rows[2:]...)
	}
	var b strings.Builder
	b.WriteString("<table>")
	if len(rows) > 0 {
		b.WriteString("<thead><tr>")
		for _, c := range rows[0] {
			b.WriteString("<th>")
			b.WriteString(inline(c))
			b.WriteString("</th>")
		}
		b.WriteString("</tr></thead>")
	}
	b.WriteString("<tbody>")
	for _, row := range rows[1:] {
		b.WriteString("<tr>")
		for _, c := range row {
			b.WriteString("<td>")
			b.WriteString(inline(c))
			b.WriteString("</td>")
		}
		b.WriteString("</tr>")
	}
	b.WriteString("</tbody></table>\n")
	return b.String()
}

func isSeparator(row []string) bool {
	if len(row) == 0 {
		return false
	}
	for _, c := range row {
		c = strings.TrimSpace(c)
		if c == "" {
			return false
		}
		for _, r := range c {
			if r != '-' && r != ':' {
				return false
			}
		}
	}
	return true
}

func inline(s string) string {
	out := html.EscapeString(s)
	out = boldRe.ReplaceAllString(out, "<strong>$1</strong>")
	out = codeRe.ReplaceAllString(out, "<code>$1</code>")
	out = linkRe.ReplaceAllStringFunc(out, func(m string) string {
		parts := linkRe.FindStringSubmatch(m)
		if len(parts) != 3 || !safeURL(parts[2]) {
			return m
		}
		return `<a href="` + parts[2] + `">` + parts[1] + `</a>`
	})
	return out
}

func safeURL(u string) bool {
	return strings.HasPrefix(u, "http://") ||
		strings.HasPrefix(u, "https://") ||
		strings.HasPrefix(u, "#") ||
		strings.HasPrefix(u, "/") ||
		strings.HasPrefix(u, "./")
}
