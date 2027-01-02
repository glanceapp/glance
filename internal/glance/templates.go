package glance

import (
	"fmt"
	"html"
	"html/template"
	"math"
	"strconv"
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

var intl = message.NewPrinter(language.English)

var globalTemplateFunctions = template.FuncMap{
	"formatApproxNumber": formatApproxNumber,
	"formatNumber":       intl.Sprint,
	"safeCSS": func(str string) template.CSS {
		return template.CSS(str)
	},
	"safeURL": func(str string) template.URL {
		return template.URL(str)
	},
	"safeHTML": func(str string) template.HTML {
		return template.HTML(str)
	},
	"urlSrcAttr": urlSrcAttr,
	"absInt": func(i int) int {
		return int(math.Abs(float64(i)))
	},
	"formatPrice": func(price float64) string {
		return intl.Sprintf("%.2f", price)
	},
	"formatPriceWithPrecision": func(precision int, price float64) string {
		return intl.Sprintf("%."+strconv.Itoa(precision)+"f", price)
	},
	"dynamicRelativeTimeAttrs": dynamicRelativeTimeAttrs,
	"formatServerMegabytes": func(mb uint64) template.HTML {
		var value string
		var label string

		if mb < 1_000 {
			value = strconv.FormatUint(mb, 10)
			label = "MB"
		} else if mb < 1_000_000 {
			if mb < 10_000 {
				value = fmt.Sprintf("%.1f", float64(mb)/1_000)
			} else {
				value = strconv.FormatUint(mb/1_000, 10)
			}

			label = "GB"
		} else {
			value = fmt.Sprintf("%.1f", float64(mb)/1_000_000)
			label = "TB"
		}

		return template.HTML(value + ` <span class="color-base size-h5">` + label + `</span>`)
	},
}

func mustParseTemplate(primary string, dependencies ...string) *template.Template {
	t, err := template.New(primary).
		Funcs(globalTemplateFunctions).
		ParseFS(templateFS, append([]string{primary}, dependencies...)...)

	if err != nil {
		panic(err)
	}

	return t
}

func formatApproxNumber(count int) string {
	if count < 1_000 {
		return strconv.Itoa(count)
	}

	if count < 10_000 {
		return strconv.FormatFloat(float64(count)/1_000, 'f', 1, 64) + "k"
	}

	if count < 1_000_000 {
		return strconv.Itoa(count/1_000) + "k"
	}

	return strconv.FormatFloat(float64(count)/1_000_000, 'f', 1, 64) + "m"
}

func dynamicRelativeTimeAttrs(t interface{ Unix() int64 }) template.HTMLAttr {
	return template.HTMLAttr(`data-dynamic-relative-time="` + strconv.FormatInt(t.Unix(), 10) + `"`)
}

// urlSrcAttr returns a complete `src="..."` attribute for the given URL.
//
// html/template escapes parentheses in URL attributes so that the output can
// also be embedded in unquoted CSS url(...) constructs. This makes some image
// servers (such as thumbor) serve broken images, since parentheses are legal
// unencoded in URLs per RFC 3986 yet those servers fail to decode their
// percent-encoded form. Building the attribute manually keeps them intact
// while applying the same safety rules as html/template: unsafe schemes are
// defanged and HTML metacharacters are escaped.
func urlSrcAttr(url string) template.HTMLAttr {
	if !isSafeURLScheme(url) {
		url = "#ZgotmplZ" // same failsafe as html/template
	}

	return template.HTMLAttr(`src="` + html.EscapeString(url) + `"`)
}

// isSafeURLScheme mirrors html/template's private isSafeURL: it reports
// whether the URL is relative or uses the http, https or mailto scheme.
func isSafeURLScheme(s string) bool {
	if scheme, _, ok := strings.Cut(s, ":"); ok && !strings.Contains(scheme, "/") {
		if !strings.EqualFold(scheme, "http") &&
			!strings.EqualFold(scheme, "https") &&
			!strings.EqualFold(scheme, "mailto") {
			return false
		}
	}

	return true
}
