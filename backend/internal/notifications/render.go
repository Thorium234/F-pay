package notifications

import (
	"net/http"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/Thorium234/F-pay/backend/internal/httpx"
)

const (
	maxTemplateLength = 1000
	maxMessageLength  = 1000
)

var (
	templateCodeRe = regexp.MustCompile(`^[A-Z][A-Z0-9_]{1,99}$`)
	placeholderRe  = regexp.MustCompile(`\{\{\s*([A-Za-z_][A-Za-z0-9_]*)\s*\}\}`)
	phoneRe        = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
)

// NormalizePhone validates an E.164 phone number and returns it trimmed.
func NormalizePhone(raw string) (string, error) {
	phone := strings.TrimSpace(raw)
	if !phoneRe.MatchString(phone) {
		return "", httpx.Validation(map[string]string{
			"recipient": "Phone number must be in international format, for example +254700000000.",
		})
	}
	return phone, nil
}

// MaskPhone hides the middle digits of an E.164 phone number for display and logs.
func MaskPhone(phone string) string {
	n := len(phone)
	if n <= 7 {
		return strings.Repeat("*", n)
	}
	return phone[:5] + strings.Repeat("*", n-7) + phone[n-2:]
}

// ValidateTemplateCode checks a notification template code.
func ValidateTemplateCode(code string) error {
	if !templateCodeRe.MatchString(code) {
		return httpx.Validation(map[string]string{
			"template_code": "Use 2 to 100 uppercase letters, digits or underscores, starting with a letter.",
		})
	}
	return nil
}

// ValidateTemplateMessage checks template text and placeholder syntax.
func ValidateTemplateMessage(message string) error {
	if strings.TrimSpace(message) == "" {
		return httpx.Validation(map[string]string{"message_template": "Message template is required."})
	}
	if utf8.RuneCountInString(message) > maxTemplateLength {
		return httpx.Validation(map[string]string{"message_template": "Message template must be 1000 characters or fewer."})
	}
	rest := placeholderRe.ReplaceAllString(message, "")
	if strings.Contains(rest, "{{") || strings.Contains(rest, "}}") {
		return httpx.Validation(map[string]string{
			"message_template": "Placeholders must use the form {{variable_name}} with letters, digits or underscores.",
		})
	}
	return nil
}

// TemplateVariables returns the sorted variable names used in a template.
func TemplateVariables(message string) []string {
	seen := map[string]struct{}{}
	for _, m := range placeholderRe.FindAllStringSubmatch(message, -1) {
		seen[m[1]] = struct{}{}
	}
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// RenderTemplate replaces placeholders with values and fails if any variable is missing.
func RenderTemplate(message string, vars map[string]string) (string, error) {
	missing := make([]string, 0)
	for _, name := range TemplateVariables(message) {
		if _, ok := vars[name]; !ok {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return "", httpx.NewError(http.StatusUnprocessableEntity, "TEMPLATE_VARIABLES_MISSING",
			"Missing values for template variables: "+strings.Join(missing, ", ")+".",
			map[string]string{"variables": strings.Join(missing, ",")})
	}
	rendered := placeholderRe.ReplaceAllStringFunc(message, func(token string) string {
		m := placeholderRe.FindStringSubmatch(token)
		return vars[m[1]]
	})
	if utf8.RuneCountInString(rendered) > maxMessageLength {
		return "", httpx.Validation(map[string]string{
			"message": "Rendered message must be 1000 characters or fewer.",
		})
	}
	return rendered, nil
}
