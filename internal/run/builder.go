package run

import "strings"

type builder struct {
	args []string
}

func (b *builder) word(s string) {
	b.args = append(b.args, s)
}

func (b *builder) flag(name, value string) {
	if value == "" {
		return
	}
	b.flagKeepEmpty(name, value)
}

func (b *builder) flagKeepEmpty(name, value string) {
	b.args = append(b.args, name, quote(value))
}

func (b *builder) boolFlag(name string, on bool) {
	if on {
		b.args = append(b.args, name)
	}
}

func (b *builder) repeat(name string, values []string) {
	for _, v := range values {
		if v == "" {
			continue
		}
		b.args = append(b.args, name, quote(v))
	}
}

func (b *builder) kv(name, key, value string) {
	b.args = append(b.args, name, quote(key+"="+value))
}

func (b *builder) String(pretty bool) string {
	if !pretty {
		return strings.Join(b.args, " ")
	}
	if len(b.args) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString(b.args[0])
	for i := 1; i < len(b.args); i++ {
		sb.WriteString(" \\\n  ")
		sb.WriteString(b.args[i])
		if strings.HasPrefix(b.args[i], "-") && i+1 < len(b.args) && !strings.HasPrefix(b.args[i+1], "-") {
			sb.WriteByte(' ')
			i++
			sb.WriteString(b.args[i])
		}
	}
	return sb.String()
}
