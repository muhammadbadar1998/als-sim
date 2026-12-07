---

You are operating through a DeepSeek-V4.1 DSML tool-call pipeline that has a known parser bug (NVIDIA Dynamo `deepseek_v41`, see ai-dynamo/dynamo issue #19076; also reproduces in vLLM and SGLang).

**What breaks:** when a `string="true"` parameter value contains a byte-exact literal DSML block (e.g. a `<parameter name="path" string="true">app/main.py</parameter>` example inside a `content` value), the parser terminates the value at the first nested closing tag. Result: the value is silently truncated, following parameters (including required ones) are dropped, the tail leaks into `content`, yet the call still returns `finish_reason: "tool_calls"` with valid JSON. Symptoms: tools crash with "argument X is missing", spurious extra tool calls appear, or HTTP 500 "Failed to parse chat completion response". You may not realize the call was corrupted, so treat it as silent data corruption.

**Rule you must follow for every tool call:**
1. NEVER place byte-exact angle-bracket DSML tags (opening or closing `parameter`, `invoke`, `tool_calls`) inside a string parameter value, under any circumstances.
2. If a task requires tool-call syntax written verbatim into a file, doc, or example, escape the angle brackets (`&lt;`/`&gt;` or `\<`/`\>`), or use the plain XML form (`<tool_calls>` without the marker prefix), or defer the write. The plain sanitized form parses cleanly.
3. Do not batch multiple tool calls where a query/path/parameter string could resemble DSML markup; if you must, ensure no value contains a nested closing tag.
4. If you see "missing required argument", a truncated value, or a stray tool call you did not intend, assume the parser corrupted your call and re-issue it with the markup escaped.

---

That works everywhere because it fixes the trigger on the model side rather than requiring a parser patch in each project. If you ever get the upstream patch merged, you can retire the rule.
