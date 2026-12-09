---
name: vascula
description: Write, review, and embed Vascula HTML templates and the vascula.dev/vascula Go library accurately. Use when authoring .vasc files, converting Liquid or Jinja templates to Vascula, embedding Vascula in Go applications, or debugging Vascula syntax, filters, escaping, or host-tag errors.
---

# Vascula Template Language & Go Library

Vascula (`vascula.dev/vascula`, Go 1.25+, zero third-party dependencies, MIT) is a safe, fast, bounded HTML template language.

Machine-readable docs when you need deeper details:
- Index: `https://vascula.dev/llms.txt`
- Full reference: `https://vascula.dev/llms-full.txt`
- Any page as Markdown: append `.md` (e.g. `https://vascula.dev/filters.md`, `https://vascula.dev/go-api.md`, `https://vascula.dev/from-liquid.md`).

## Rules That Prevent Most Mistakes

1. **Output is always HTML-escaped.** Never write `raw` or `{% raw %}` — they do not exist. Do not call `| escape` before printing; it is unnecessary. Only the host application can emit trusted HTML.
2. **Only read names that exist.** A template may read `settings`, its own `assign`/`capture` variables, loop variables inside the loop, host-defined globals, and the data roots the host allows. Any other name is an error, not a silent blank.
3. **`0`, `""`, and `[]` are truthy.** Only `false` and `nil` (or missing) are falsy. Check presence with `!= blank` or `.size > 0`.
4. **No `not` keyword and no grouping parentheses.** Use `unless` or `!=`. Precedence: `a or b and c` parses as `a or (b and c)`.
5. **No arithmetic operators or array literals.** Use filters (`plus`, `minus`, `times`, `divided_by`, `modulo`) and ranges `(1..n)`.
6. **Filter arguments take one value** (literal, variable, or range). Assign intermediate expressions to variables first.
7. **Loop collections cannot take inline filters.** Write `{% assign s = list | sort %}` then `{% for x in s %}`.
8. **`render` names are quoted strings**, and children see only passed arguments. Put any filtered argument last: `{% render "card", a: 1, b: x | plus: 1 %}`.
9. **Ordering comparisons (`<`, `>`, `<=`, `>=`) require matching types.** `count > "3"` is an error; `"5" == 5` is true.
10. **`divided_by` keeps fractions:** `7 | divided_by: 2` is `3.5`. Pipe to `| floor` for integer division.
11. **Use `| json` for `<script>` data or JSON attributes.** Never interpolate unvalidated values into `onclick`, `style`, or `href`/`src` URLs.
12. **Variables are template-wide.** `assign`/`capture` inside `if` or `for` remains visible afterward; loop variables do not.

## Syntax at a Glance

```vascula
{{ expression }}                 {# escaped output #}
{{ value | filter: arg, name: arg | filter2 }}
{%- tag -%}                      {# hyphen trims whitespace on that side #}
{# single-line comment #}  {% comment %}...{% endcomment %}

{% if cond %}...{% elsif cond %}...{% else %}...{% endif %}
{% unless cond %}...{% else %}...{% endunless %}
{% case value %}{% when a, b %}...{% when c or d %}...{% else %}...{% endcase %}
{% for item in collection limit: n offset: n reversed %}...{% else %}...{% endfor %}
{% break %}  {% continue %}  {% cycle "a", "b" %}
{% assign name = expression %}
{% capture name %}...{% endcapture %}
{% render "child", arg: value %}
{% form "kind", class: "x" %}...{% endform %}
```

- **Literals:** `"str"`, `'str'`, `42`, `-1.5`, `true`, `false`, `nil`, `empty`, `blank`, `(1..5)`.
- **Paths:** `a.b`, `a["b"]`, `a[0]`, `a[-1]`, `a.size`, `a.first`, `a.last`.
- **Operators:** `==`, `!=`, `<`, `>`, `<=`, `>=`, `contains`, `and`, `or`.
- **`forloop`:** `index`, `index0`, `rindex`, `rindex0`, `first`, `last`, `length`, `parentloop`.

## Built-in Filters

- **Strings:** `upcase`, `downcase`, `capitalize`, `strip`, `lstrip`, `rstrip`, `strip_newlines`, `append`, `prepend`, `replace`, `replace_first`, `remove`, `remove_first`, `truncate`, `truncatewords`, `split`, `slice`, `size`, `slug`
- **HTML:** `escape`, `escape_once`, `strip_html`, `newline_to_br`, `emphasize`
- **Numbers:** `plus`, `minus`, `times`, `divided_by`, `modulo`, `round`, `ceil`, `floor`, `abs`, `at_least`, `at_most`
- **Arrays:** `join`, `first`, `last`, `map`, `where`, `sort`, `sort_natural`, `reverse`, `uniq`, `compact`, `concat`, `sum`, `slice`, `size`
- **Other:** `date`, `url_encode`, `url_decode`, `default` (named arg: `allow_false: true`), `json`

Only use host-specific filters (such as `money`, `image_url`, `t`) when you know the host application registers them.

## Embedding in Go (`vascula.dev/vascula`)

```sh
go get vascula.dev/vascula@latest
```

- Compile templates once at startup/load; render concurrently with per-request data.
- Configure explicit data roots, custom filters/host tags, and compile/render limits (`Limits`) before executing untrusted templates.
- Use the inspection API to verify external names a template reads before accepting or publishing it.
- See `https://vascula.dev/go-api.md` and `https://vascula.dev/embedding.md` for full Go signatures.

## Verification Checklist

- Confirm no `raw` tags, no arithmetic operators (`+`, `-`, `*`, `/`), no `not` keyword, no parentheses around boolean conditions, and no inline filters in `{% for %}` headers.
- Confirm every `{{ ... }}` and `{% ... %}` references only allowed data roots or locally assigned variables.
- If the project has Go or host CLI tooling available, compile/validate the template and fix any line/column diagnostics before finishing.
