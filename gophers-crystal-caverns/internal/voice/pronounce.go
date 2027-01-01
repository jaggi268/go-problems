package voice

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"
)

// The voice model silently skips words missing from its dictionary, which
// includes most Go terms and many plurals. This file finds a pronunciation
// for every word instead.

// respell lists words to say as other words.
var respell = map[string]string{
	"ch": "channel", "cmd": "command", "ctx": "context", "pkg": "package", "vs": "versus",
	"println": "print line", "printf": "print F", "sprintf": "S print F", "errorf": "error F",
	"gomaxprocs": "go max procs", "gomemlimit": "go mem limit", "setenv": "set env", "sql": "sequel",
	"dept": "department", "ilike": "I like", "inorder": "in order", "jsonb": "json B", "psql": "P sequel", "qty": "quantity", "seq": "sequence",
	"aws": "A W S", "id": "I D", "io": "I O", "os": "O S",
}

// phonemes lists pronunciations the dictionary lacks or gets wrong.
var phonemes = map[string]string{
	"a": "ɐ", "async": "ˈ A s ˌ ɪ ŋ k", "chan": "ʧ ˈ æ n", "config": "k ˈ ɑ n f ɪ ɡ", "enum": "ˈ i n ə m",
	"env": "ˈ ɛ n v", "err": "ˈ ɛ ɹ", "errgroup": "ˈ ɛ ɹ ɡ ɹ ˌ u p", "func": "f ˈ ʌ ŋ k",
	"goroutine": "ɡ ˌ O ɹ u t ˈ i n", "int": "ˈ ɪ n t", "iterator": "ˈ ɪ t ə ɹ ˌ A t ə ɹ",
	"json": "ʤ ˈ A s ˌ ɑ n", "kafka": "k ˈ ɑ f k ə", "len": "l ˈ ɛ n", "mem": "m ˈ ɛ m",
	"multi": "m ˈ ʌ l t i", "non": "n ˌ ɑ n", "dir": "d ˈ ɜ ɹ", "mutex": "m j ˈ u t ˌ ɛ k s", "nats": "n ˈ æ t s", "pprof": "p ˈ i p ɹ ˌ ɑ f", "procs": "p ɹ ˈ ɑ k s",
	"brin": "b ɹ ˈ ɪ n", "denormalize": "d i n ˈ ɔ ɹ m ə l ˌ I z", "kth": "k ˈ A θ", "postgresql": "p ˈ O s t ɡ ɹ ɛ s k j ˌ u ˈ ɛ l",
	"redis": "ɹ ˈ ɛ d ɪ s", "struct": "s t ɹ ˈ ʌ k t", "syscall": "s ˈ ɪ s k ˌ ɔ l",
	"util": "j ˈ u t ɪ l", "var": "v ˈ ɑ ɹ",
}

// letters are the names of the letters, for spelling out acronyms.
var letters = map[rune]string{
	'a': "ˈ A", 'b': "b ˈ i", 'c': "s ˈ i", 'd': "d ˈ i", 'e': "ˈ i", 'f': "ˈ ɛ f", 'g': "ʤ ˈ i",
	'h': "ˈ A ʧ", 'i': "ˈ I", 'j': "ʤ ˈ A", 'k': "k ˈ A", 'l': "ˈ ɛ l", 'm': "ˈ ɛ m", 'n': "ˈ ɛ n",
	'o': "ˈ O", 'p': "p ˈ i", 'q': "k j ˈ u", 'r': "ˈ ɑ ɹ", 's': "ˈ ɛ s", 't': "t ˈ i", 'u': "j ˈ u",
	'v': "v ˈ i", 'w': "d ˈ ʌ b ᵊ l j u", 'x': "ˈ ɛ k s", 'y': "w ˈ I", 'z': "z ˈ i",
}

// symbols turns Go syntax and punctuation into speakable text, in order.
var symbols = []struct {
	re   *regexp.Regexp
	with string
}{
	{regexp.MustCompile("[`\"“”{}]|&\\b"), " "},
	{regexp.MustCompile(`[‘’]`), "'"},
	{regexp.MustCompile(`(\d)\.(\d)`), "$1 point $2"},
	{regexp.MustCompile(`(\d)\+`), "$1 or later"},
	{regexp.MustCompile(`:=`), " colon equals "},
	{regexp.MustCompile(`\+=`), " plus equals "},
	{regexp.MustCompile(`!=`), " not equals "},
	{regexp.MustCompile(`==?`), " equals "},
	{regexp.MustCompile(`<-`), " arrow "},
	{regexp.MustCompile(`\[\](\w)`), "slice of $1"},
	{regexp.MustCompile(`(\w)\[(\w+)\]`), "$1 of $2"},
	{regexp.MustCompile(`\*(\w)`), "pointer to $1"},
	{regexp.MustCompile(`%`), " percent "},
	{regexp.MustCompile(`~`), " tilde "},
	{regexp.MustCompile(`\s[—–-]+\s|[—–…()]`), ", "},
	{regexp.MustCompile(`(\w)\.(\w)`), "$1 $2"},
}

var (
	pieces = regexp.MustCompile(`[\p{L}\p{N}]+(?:'\p{L}+)*|[.,?!;:]`)
	humps  = regexp.MustCompile(`([a-z])([A-Z0-9])|([A-Z])([A-Z][a-z])|([0-9])([A-Za-z])|([A-Z])([0-9])`)
)

type dictionary map[string]string

// readDictionary parses "word p h o n e m e s" lines, keeping the first entry.
func readDictionary(r io.Reader) (dictionary, error) {
	d := make(dictionary, 180_000)
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		if word, ph, ok := strings.Cut(strings.TrimSpace(sc.Text()), " "); ok {
			if _, seen := d[word]; !seen {
				d[word] = ph
			}
		}
	}
	return d, sc.Err()
}

// prepare converts text for the voice engine. It returns the text to speak
// and a lexicon with a pronunciation for every word in it.
func (d dictionary) prepare(text string) (spoken, lexicon string) {
	for _, s := range symbols {
		text = s.re.ReplaceAllString(text, s.with)
	}
	var out, lex strings.Builder
	alias := map[string]string{} // pronunciation -> made-up word
	for _, piece := range pieces.FindAllString(text, -1) {
		if strings.Contains(".,?!;:", piece) {
			if out.Len() > 0 {
				out.WriteString(piece)
			}
			continue
		}
		if piece == "A" { // the article, not the letter
			piece = "a"
		}
		for _, ph := range d.word(piece) {
			if alias[ph] == "" {
				// Made-up words avoid the engine's own splitting and case rules.
				alias[ph] = fmt.Sprintf("qz%c%c%c", 'a'+len(alias)/676%26, 'a'+len(alias)/26%26, 'a'+len(alias)%26)
				fmt.Fprintf(&lex, "%s %s\n", alias[ph], ph)
			}
			out.WriteString(" " + alias[ph])
		}
	}
	return strings.TrimSpace(out.String()), lex.String()
}

// word returns the pronunciation of each spoken word in w.
func (d dictionary) word(w string) []string {
	low := strings.ToLower(w)
	if as, ok := respell[low]; ok {
		return d.words(strings.Fields(as))
	}
	if ph := d.known(low); ph != "" && w != "A" {
		return []string{ph}
	}
	// Acronyms such as DNS are not plurals, but URLs and API's are.
	acronym := strings.TrimSuffix(strings.TrimSuffix(w, "s"), "'")
	if acronym != w && len(acronym) > 1 && acronym == strings.ToUpper(acronym) {
		ph := d.word(acronym)
		ph[len(ph)-1] = plural(ph[len(ph)-1])
		return ph
	}
	if w != strings.ToUpper(w) {
		if ph := d.inflected(low); ph != "" {
			return []string{ph}
		}
	}
	if w[0] >= '0' && w[0] <= '9' && strings.Trim(w, "0123456789") == "" {
		return d.words(strings.Fields(number(w)))
	}
	if parts := strings.Fields(humps.ReplaceAllString(w, "$1$3$5$7 $2$4$6$8")); len(parts) > 1 {
		return d.words(parts)
	}
	if w != strings.ToUpper(w) {
		// Compounds, such as leaderboard.
		for i := len(low) - 3; i >= 3; i-- {
			if a, b := d.known(low[:i]), d.known(low[i:]); a != "" {
				if b == "" {
					b = d.inflected(low[i:])
				}
				if b != "" {
					return []string{a + " " + b}
				}
			}
		}
	}
	var spelled []string
	for _, r := range low {
		if ph := letters[r]; ph != "" {
			spelled = append(spelled, ph)
		} else if unicode.IsDigit(r) && r < 128 {
			spelled = append(spelled, d.words([]string{digits[r-'0']})...)
		}
	}
	return spelled
}

func (d dictionary) words(ws []string) []string {
	var out []string
	for _, w := range ws {
		out = append(out, d.word(w)...)
	}
	return out
}

func (d dictionary) known(low string) string {
	if ph := phonemes[low]; ph != "" {
		return ph
	}
	if r := []rune(low); len(r) == 1 && letters[r[0]] != "" {
		return letters[r[0]]
	}
	return d[low]
}

// inflected handles plurals, possessives and verb endings of known words.
func (d dictionary) inflected(low string) string {
	stem := func(s string) string {
		if len(s) < 2 {
			return ""
		}
		if ph := d.known(s); ph != "" {
			return ph
		}
		if ph := d.known(s + "e"); ph != "" {
			return ph
		}
		if n := len(s); n > 3 && s[n-1] == s[n-2] { // stopped -> stop
			return d.known(s[:n-1])
		}
		if s[len(s)-1] == 'i' { // queries -> query
			return d.known(s[:len(s)-1] + "y")
		}
		return ""
	}
	for _, rule := range []struct {
		suffix string
		add    func(string) string
	}{
		{"'s", plural}, {"s'", plural}, {"s", plural}, {"es", plural},
		{"ed", past}, {"d", past},
		{"ing", func(p string) string { return p + " ɪ ŋ" }},
		{"er", func(p string) string { return p + " ə ɹ" }},
		{"able", func(p string) string { return p + " ə b ᵊ l" }},
	} {
		if base, ok := strings.CutSuffix(low, rule.suffix); ok {
			if ph := stem(base); ph != "" {
				return rule.add(ph)
			}
			if strings.HasPrefix(rule.suffix, "'") { // what's in a compound: iterator's
				if ph := d.inflected(base); ph != "" {
					return rule.add(ph)
				}
			}
		}
	}
	return ""
}

func endsIn(ph, set string) bool {
	f := strings.Fields(ph)
	return len(f) > 0 && strings.Contains(set, f[len(f)-1])
}

func plural(ph string) string {
	switch {
	case endsIn(ph, "szʃʒʧʤ"):
		return ph + " ᵻ z"
	case endsIn(ph, "ptkfθ"):
		return ph + " s"
	}
	return ph + " z"
}

func past(ph string) string {
	switch {
	case endsIn(ph, "td"):
		return ph + " ᵻ d"
	case endsIn(ph, "pkfθsʃʧ"):
		return ph + " t"
	}
	return ph + " d"
}

var (
	digits = []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten",
		"eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen"}
	tens = []string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}
)

// number spells out digits; long ones are read digit by digit.
func number(s string) string {
	if len(s) > 6 || (len(s) > 1 && s[0] == '0') {
		var out []string
		for _, r := range s {
			out = append(out, digits[r-'0'])
		}
		return strings.Join(out, " ")
	}
	n := 0
	for _, r := range s {
		n = n*10 + int(r-'0')
	}
	return spell(n)
}

func spell(n int) string {
	join := func(head string, rest int) string {
		if rest == 0 {
			return head
		}
		return head + " " + spell(rest)
	}
	switch {
	case n < 20:
		return digits[n]
	case n < 100:
		return join(tens[n/10], n%10)
	case n < 1000:
		return join(digits[n/100]+" hundred", n%100)
	}
	return join(spell(n/1000)+" thousand", n%1000)
}
