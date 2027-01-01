package architecture

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// markdownDirs are the directories whose .md files the document path gate
// reads for inline-code citations and Markdown links.
var markdownDirs = []string{"docs/adr", "docs/planning"}

// htmlDirs are the directories whose .html files the document path gate reads
// for href and src attributes.
var htmlDirs = []string{"docs/modularization", "docs/reviews"}

// reStruckSpan matches one struck span of a line, whose content is history.
var reStruckSpan = regexp.MustCompile(`~~.*?~~`)

// reCodeSpan matches one inline-code span of a line.
var reCodeSpan = regexp.MustCompile("`([^`]*)`")

// reMarkdownLink matches one Markdown link, text and target together.
var reMarkdownLink = regexp.MustCompile(`\]\(([^)]*)\)`)

// reHTMLAttribute matches one href or src attribute of an HTML file.
var reHTMLAttribute = regexp.MustCompile(`\b(?:href|src)="([^"]*)"`)

// reLineReference matches a trailing line reference of a citation.
var reLineReference = regexp.MustCompile(`:[0-9]+(?:-[0-9]+)?$`)

// reAnchor matches a trailing anchor of a citation or a link target.
var reAnchor = regexp.MustCompile(`#[^#]*$`)

// reMarkdownFence opens or closes a fenced code block of a Markdown file.
var reMarkdownFence = regexp.MustCompile("^(```|~~~)")

// reRecordNumber matches a citation that names a decision record by number
// alone, as the shorthand of the plans does.
var reRecordNumber = regexp.MustCompile(`^(docs/adr/[0-9]{4})$`)

// citationPlaceholders are the markers of a citation that names no real path.
var citationPlaceholders = []string{"...", "<", ">", "*", "YYYY", "NN", "SUPERB"}

// absoluteTargets are the prefixes of a link target that is not relative.
var absoluteTargets = []string{"http:", "https:", "mailto:", "#", "/"}

// citedPathViolations applies the document path gate below root and returns
// one line per citation that names nothing, each as file:line: path, and a
// final line with the count.
func citedPathViolations(root string) ([]string, error) {
	var found []string

	for _, dir := range markdownDirs {
		violations, err := citedViolationsBelow(root, dir, ".md", markdownViolations)
		if err != nil {
			return nil, err
		}

		found = append(found, violations...)
	}

	for _, dir := range htmlDirs {
		violations, err := citedViolationsBelow(root, dir, ".html", htmlViolations)
		if err != nil {
			return nil, err
		}

		found = append(found, violations...)
	}

	slices.Sort(found)

	if len(found) == 0 {
		return nil, nil
	}

	return append(found, strconv.Itoa(len(found))+" cited document paths do not exist"), nil
}

// citedViolationsBelow applies one check to every file of one suffix below
// dir, which it reads only where it exists.
func citedViolationsBelow(root, dir, suffix string, check func(string, string, string) []string) ([]string, error) {
	base := filepath.Join(root, dir)

	var found []string

	err := filepath.WalkDir(base, func(path string, entry fs.DirEntry, walkErr error) error {
		switch {
		case walkErr != nil:
			return walkErr
		case entry.IsDir() || !strings.HasSuffix(entry.Name(), suffix):
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		found = append(found, check(root, relative, string(content))...)

		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	return found, nil
}

// markdownViolations returns every citation of one Markdown file that names
// nothing: an inline-code span that starts with docs/ and a Markdown link
// target that is relative, each resolved from the file. A fenced code block
// holds code, not citations, so its lines stay unread.
func markdownViolations(root, file, content string) []string {
	var found []string

	fenced := false

	docNames := docNames(root)

	for number, line := range strings.Split(content, "\n") {
		if reMarkdownFence.MatchString(strings.TrimSpace(line)) {
			fenced = !fenced

			continue
		}

		if fenced {
			continue
		}

		for _, path := range codeSpanTargets(line, docNames) {
			if !pathExists(filepath.Join(root, path)) && !recordNumberExists(root, path) {
				found = append(found, file+":"+strconv.Itoa(number+1)+": "+path)
			}
		}

		for _, target := range markdownLinkTargets(reCodeSpan.ReplaceAllStringFunc(line, func(span string) string {
			return strings.Repeat(" ", len(span))
		})) {
			resolved := filepath.Join(filepath.Dir(file), target)
			if !pathExists(filepath.Join(root, resolved)) {
				found = append(found, file+":"+strconv.Itoa(number+1)+": "+target)
			}
		}
	}

	return found
}

// htmlViolations returns every href and src attribute of one HTML file whose
// value is a relative path that names nothing, resolved from the file.
func htmlViolations(root, file, content string) []string {
	var found []string

	for number, line := range strings.Split(content, "\n") {
		for _, attribute := range reHTMLAttribute.FindAllStringSubmatch(line, -1) {
			target := attribute[1]
			if isAbsoluteTarget(target) || target == "" {
				continue
			}

			target = reAnchor.ReplaceAllString(target, "")

			resolved := filepath.Join(filepath.Dir(file), target)
			if !pathExists(filepath.Join(root, resolved)) {
				found = append(found, file+":"+strconv.Itoa(number+1)+": "+target)
			}
		}
	}

	return found
}

// docNames lists with one walk of docs the names that exist directly below
// it: the home of every path a citation of the documents may start from.
func docNames(root string) []string {
	entries, err := os.ReadDir(filepath.Join(root, "docs"))
	if err != nil {
		return nil
	}

	names := make([]string, 0, len(entries))

	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	slices.Sort(names)

	return names
}

// codeSpanTargets returns the stripped paths of the inline-code spans of a
// line that the citation rule reads: one that starts with docs/, whose first
// segment names an entry of docs, so a path of another repository or a
// directory only planned stays out, and that no struck span of the line
// holds.
func codeSpanTargets(line string, docNames []string) []string {
	unstruck := reStruckSpan.ReplaceAllStringFunc(line, func(struck string) string {
		return strings.Repeat(" ", len(struck))
	})

	var targets []string

	for _, span := range reCodeSpan.FindAllStringSubmatch(unstruck, -1) {
		raw := span[1]
		if !startsInDocs(raw, docNames) {
			continue
		}

		if containsPlaceholder(raw) {
			continue
		}

		path := reAnchor.ReplaceAllString(raw, "")
		path = reLineReference.ReplaceAllString(path, "")
		path = strings.TrimRight(path, ".,;:!?)")

		if path == "" {
			continue
		}

		targets = append(targets, path)
	}

	return targets
}

// containsPlaceholder decides whether a citation carries a marker that names
// no real path.
func containsPlaceholder(raw string) bool {
	return slices.ContainsFunc(citationPlaceholders, func(marker string) bool {
		return strings.Contains(raw, marker)
	})
}

// startsInDocs decides whether a citation starts in docs of the tree: its
// first segment after docs/ must name an entry that docs holds, so a path of
// another repository or a directory only planned stays out of the gate.
func startsInDocs(raw string, docNames []string) bool {
	if !strings.HasPrefix(raw, "docs/") {
		return false
	}

	rest := strings.TrimPrefix(raw, "docs/")

	first, _, _ := strings.Cut(rest, "/")

	return slices.Contains(docNames, first)
}

// isAbsoluteTarget decides whether a link target is not relative to the file.
func isAbsoluteTarget(target string) bool {
	return slices.ContainsFunc(absoluteTargets, func(prefix string) bool {
		return strings.HasPrefix(target, prefix)
	})
}

// markdownLinkTargets returns the link targets of a line that are relative:
// not a URL, not an anchor, and not empty.
func markdownLinkTargets(line string) []string {
	var targets []string

	for _, link := range reMarkdownLink.FindAllStringSubmatch(line, -1) {
		target := strings.Fields(link[1])
		if len(target) == 0 || isAbsoluteTarget(target[0]) {
			continue
		}

		targets = append(targets, target[0])
	}

	return targets
}

// pathExists decides whether a path of the tree names a file or a directory.
func pathExists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}

// recordNumberExists decides whether a citation that names a decision record
// by number alone, as docs/adr/0004 does, has a record of that number: one
// file of the records whose name starts with it.
func recordNumberExists(root, path string) bool {
	match := reRecordNumber.FindStringSubmatch(path)
	if match == nil {
		return false
	}

	matches, err := filepath.Glob(filepath.Join(root, match[1]) + "-*.md")

	return err == nil && len(matches) > 0
}
