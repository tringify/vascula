# Changelog

## v1.2.1

- **Whitespace control:** `-%}` and `-}}` trim only the text that directly
  follows them. When a value or another tag came first, the trim carried over
  and removed the space after it: `{%- if on -%}{{ name }} <b>new</b>` printed
  `Ana<b>new</b>` and now prints `Ana <b>new</b>`. Comments print nothing, so
  text after a comment is still trimmed.

## v1.2.0

- **Inspection:** `Template.UnsetNames` lists every name a template assigns or
  captures but may read before that has run, which is a render error on that
  path. A host can refuse such a template when it is saved.

## v1.1.2

Faster rendering. Templates render exactly the same output, and the render
limits trip at exactly the same point.

- **Output buffer:** a template sizes its output buffer from its previous
  render, so a large page is no longer copied while it grows.
- **Escaping:** printing trusted HTML no longer unescapes it when the result
  is not needed.
- **Render limits:** a single string, number or boolean is counted against the
  limits without walking it as a collection.
- **Numbers:** text that cannot be a number is no longer parsed as one when a
  template compares or calculates with it.

## v1.1.1

- **Inspection:** listing the names and filters a large template reads is
  faster: each position's line and column comes from a line index built once,
  instead of counting from the start of the source.

## v1.1.0

- **Filters:** the `slug` filter makes a URL- and attribute-safe name from text.
- **Filters:** the `emphasize` filter escapes text and wraps the listed words
  in `<em>` (whole words, any case, any script).
- **Output observation:** a variable printed through a single `emphasize`
  filter is observed, with `OutputSpan.Markup` set.
- **Inspection:** `Template.FilterNames` lists every filter a template calls,
  with the position of its first call; `IsBuiltinFilter` and `BuiltinFilters`
  identify Vascula's own filters.

## v1.0.1

- **Repository:** a new README, issue and pull request templates, and a code of conduct. The language and the Go API are unchanged.

## v1.0.0

The first stable release of Vascula.

- **The template language:** variables, conditions, loops and ranges,
  reusable templates with `render`, and built-in filters for strings, HTML,
  numbers, arrays, dates, URLs and JSON.
- **Safe output:** everything a template prints is HTML-escaped, JSON is safe
  in a script and in an attribute, and a URL attribute with printed parts
  cannot carry a `javascript:` URL.
- **Explicit data:** a template reads only what your application gives it,
  and you can list every name and path it reads before you use it.
- **Bounded:** limits on template size and rendering work.
- **Clear errors** with a line and column.
- **A small Go library** with no third-party dependencies, plus your own
  filters, tags and forms, values computed only when read, and typed numbers
  and dates.
