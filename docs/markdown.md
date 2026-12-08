# Markdown in app text

Pick a supported subset and document it beside the parser. Use a maintained parser when arbitrary user Markdown is required. For a fixed help view, a small deliberately limited renderer can suffice. Treat model output and user text as untrusted. Preserve code and literal punctuation, constrain link targets, and keep generated content separate from executable application markup.

Render paragraphs, headings, lists and code blocks in block flow with predictable spacing. Within a paragraph place emphasis, links and inline code on the same baseline, wrapping according to the actual glyph metrics. A clickable wrapped link needs hit targets for each visible run. Preserve indentation and whitespace in code; bound horizontal overflow to that block. Make selection, copy, keyboard link activation and resize part of the acceptance check.

The [chat fixture](../examples/chat/index.html) includes a fixed formatted reply rendered with semantic HTML as a layout reference. Its typed input is plain text. It demonstrates the appearance to compare against when implementing Markdown in a canvas or native renderer. Test escaped emphasis, a link inside a wrapped list item, accents next to code and a long unbroken token. A rich-text renderer should document unsupported syntax and how it displays it.
