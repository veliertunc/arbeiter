package sdkgen

import (
	"fmt"
	"strings"
)

// camel converts snake_case to camelCase, writing a trailing "id" as idWord ("ID" or "Id").
func camel(name, idWord string) string {
	words := strings.Split(name, "_")
	for i := 1; i < len(words); i++ {
		if words[i] == "id" {
			words[i] = idWord
		} else {
			words[i] = strings.ToUpper(words[i][:1]) + words[i][1:]
		}
	}
	return strings.Join(words, "")
}

func jsName(name string) string   { return camel(name, "ID") }
func javaName(name string) string { return camel(name, "Id") }

// joinArgs formats each argument and separates the results with commas.
func joinArgs(args []argument, format func(argument) string) string {
	parts := make([]string, len(args))
	for i, arg := range args {
		parts[i] = format(arg)
	}
	return strings.Join(parts, ", ")
}

// concatPath builds an expression that concatenates the path, for languages without interpolation.
func concatPath(op operation, encode func(string) string) string {
	parts := make([]string, len(op.path))
	for i, part := range op.path {
		if part.arg == "" {
			parts[i] = fmt.Sprintf("%q", part.literal)
		} else {
			parts[i] = encode(part.arg)
		}
	}
	return strings.Join(parts, " + ")
}

// interpolatePath replaces path arguments with the result of encode.
func interpolatePath(op operation, encode func(string) string) string {
	var b strings.Builder
	for _, part := range op.path {
		if part.arg == "" {
			b.WriteString(part.literal)
		} else {
			b.WriteString(encode(part.arg))
		}
	}
	return b.String()
}

func hasPathArgs(op operation) bool { return len(op.args) > 0 && !op.args[0].body }

func renderJS(ops []operation) string {
	var b strings.Builder
	for _, op := range ops {
		path := fmt.Sprintf("%q", op.Path)
		if hasPathArgs(op) {
			path = "`" + interpolatePath(op, func(a string) string { return "${encodeURIComponent(" + jsName(a) + ")}" }) + "`"
		}
		body := ""
		if op.hasBody() {
			var fields []string
			for _, arg := range op.bodyArgs(false) {
				if jsName(arg.name) == arg.name {
					fields = append(fields, arg.name)
				} else {
					fields = append(fields, arg.name+": "+jsName(arg.name))
				}
			}
			for _, arg := range op.bodyArgs(true) {
				fields = append(fields, fmt.Sprintf("...(%[1]s === undefined ? {} : { %[2]s: %[1]s })", jsName(arg.name), arg.name))
			}
			body = ", {}"
			if len(fields) > 0 {
				body = ", { " + strings.Join(fields, ", ") + " }"
			}
		}
		args := joinArgs(op.args, func(a argument) string {
			if a.optional {
				return jsName(a.name) + " = undefined"
			}
			return jsName(a.name)
		})
		fmt.Fprintf(&b, "  %s(%s) { return this.request(%q, %s%s); }\n", jsName(op.Name), args, op.Method, path, body)
	}
	return b.String()
}

func renderTypeScript(ops []operation) string {
	var b strings.Builder
	for _, op := range ops {
		args := joinArgs(op.args, func(a argument) string {
			if a.optional {
				return jsName(a.name) + "?: string"
			}
			return jsName(a.name) + ": string"
		})
		fmt.Fprintf(&b, "  /** %s */\n  %s(%s): Promise<AuthResult | undefined>;\n", op.Doc, jsName(op.Name), args)
	}
	return b.String()
}

func renderPython(ops []operation) string {
	var b strings.Builder
	for i, op := range ops {
		if i > 0 {
			b.WriteString("\n")
		}
		args := ""
		for _, arg := range op.args {
			if arg.optional {
				args += ", " + arg.name + ": str | None = None"
			} else {
				args += ", " + arg.name + ": str"
			}
		}
		path := fmt.Sprintf("%q", op.Path)
		if hasPathArgs(op) {
			path = `f"` + interpolatePath(op, func(a string) string { return "{_segment(" + a + ")}" }) + `"`
		}
		fmt.Fprintf(&b, "    def %s(self%s):\n        \"\"\"%s\"\"\"\n", op.Name, args, op.Doc)
		body := ""
		if op.hasBody() {
			literal := "{" + joinArgs(op.bodyArgs(false), func(a argument) string { return fmt.Sprintf("%q: %s", a.name, a.name) }) + "}"
			body = ", " + literal
			if optional := op.bodyArgs(true); len(optional) > 0 {
				fmt.Fprintf(&b, "        body = %s\n", literal)
				for _, arg := range optional {
					fmt.Fprintf(&b, "        if %[1]s is not None:\n            body[%[2]q] = %[1]s\n", arg.name, arg.name)
				}
				body = ", body"
			}
		}
		fmt.Fprintf(&b, "        return self._request(%q, %s%s)\n", op.Method, path, body)
	}
	return b.String()
}

func renderRust(ops []operation) string {
	var b strings.Builder
	for i, op := range ops {
		if i > 0 {
			b.WriteString("\n")
		}
		args := ""
		for _, arg := range op.args {
			if arg.optional {
				args += ", " + arg.name + ": Option<&str>"
			} else {
				args += ", " + arg.name + ": &str"
			}
		}
		path := fmt.Sprintf("%q", op.Path)
		if hasPathArgs(op) {
			var segments []string
			for _, part := range op.path {
				if part.arg != "" {
					segments = append(segments, "segment("+part.arg+")")
				}
			}
			path = fmt.Sprintf("&format!(%q, %s)", interpolatePath(op, func(string) string { return "{}" }), strings.Join(segments, ", "))
		}
		fmt.Fprintf(&b, "    /// %s\n    pub fn %s(&self%s) -> Result<Option<Value>, AuthError> {\n", op.Doc, op.Name, args)
		body := "None"
		if op.hasBody() {
			literal := "json!({" + joinArgs(op.bodyArgs(false), func(a argument) string { return fmt.Sprintf("%q: %s", a.name, a.name) }) + "})"
			body = "Some(" + literal + ")"
			if optional := op.bodyArgs(true); len(optional) > 0 {
				fmt.Fprintf(&b, "        let mut body = %s;\n", literal)
				for _, arg := range optional {
					fmt.Fprintf(&b, "        if let Some(%[1]s) = %[1]s { body[%[2]q] = json!(%[1]s); }\n", arg.name, arg.name)
				}
				body = "Some(body)"
			}
		}
		fmt.Fprintf(&b, "        self.request(Method::%s, %s, %s)\n    }\n", op.Method, path, body)
	}
	return b.String()
}

func renderJava(ops []operation) string {
	var b strings.Builder
	for i, op := range ops {
		if i > 0 {
			b.WriteString("\n")
		}
		doc := op.Doc
		for _, arg := range op.bodyArgs(true) {
			doc += " Pass null to omit " + javaName(arg.name) + "."
		}
		fmt.Fprintf(&b, "    /** %s */\n    public JsonNode %s(%s) {\n", doc, javaName(op.Name),
			joinArgs(op.args, func(a argument) string { return "String " + javaName(a.name) }))
		body := "null"
		if op.hasBody() {
			body = "object()"
			for _, arg := range op.bodyArgs(false) {
				body += fmt.Sprintf(".put(%q, %s)", arg.name, javaName(arg.name))
			}
			if optional := op.bodyArgs(true); len(optional) > 0 {
				fmt.Fprintf(&b, "        ObjectNode body = %s;\n", body)
				for _, arg := range optional {
					fmt.Fprintf(&b, "        if (%[1]s != null) body.put(%[2]q, %[1]s);\n", javaName(arg.name), arg.name)
				}
				body = "body"
			}
		}
		path := concatPath(op, func(a string) string { return "segment(" + javaName(a) + ")" })
		fmt.Fprintf(&b, "        return request(%q, %s, %s);\n    }\n", op.Method, path, body)
	}
	return b.String()
}

func renderCppHeader(ops []operation) string {
	var b strings.Builder
	for _, op := range ops {
		doc := op.Doc
		for _, arg := range op.bodyArgs(true) {
			doc += " An empty " + arg.name + " is omitted."
		}
		fmt.Fprintf(&b, "    /// %s\n    nlohmann::json %s(%s);\n", doc, op.Name, joinArgs(op.args, func(a argument) string {
			if a.optional {
				return "const std::string& " + a.name + " = {}"
			}
			return "const std::string& " + a.name
		}))
	}
	return b.String()
}

func renderCppSource(ops []operation) string {
	var b strings.Builder
	for i, op := range ops {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "nlohmann::json AuthClient::%s(%s) {\n", op.Name,
			joinArgs(op.args, func(a argument) string { return "const std::string& " + a.name }))
		body := ""
		if op.hasBody() {
			b.WriteString("    auto body = nlohmann::json::object();\n")
			for _, arg := range op.args {
				if arg.optional {
					fmt.Fprintf(&b, "    if (!%s.empty()) ", arg.name)
				} else if arg.body {
					b.WriteString("    ")
				}
				if arg.body {
					fmt.Fprintf(&b, "body[%q] = %s;\n", arg.name, arg.name)
				}
			}
			body = ", &body"
		}
		path := concatPath(op, func(a string) string { return "encode_segment(" + a + ")" })
		fmt.Fprintf(&b, "    return request(%q, %s%s);\n}\n", op.Method, path, body)
	}
	return b.String()
}

func cSignature(op operation) string {
	signature := "char *arbeiter_auth_" + op.Name + "(arbeiter_auth_client *client"
	for _, arg := range op.args {
		signature += ", const char *" + arg.name
	}
	return signature + ")"
}

func renderCHeader(ops []operation) string {
	var b strings.Builder
	for _, op := range ops {
		doc := op.Doc
		for _, arg := range op.bodyArgs(true) {
			doc += " A NULL or empty " + arg.name + " is omitted."
		}
		fmt.Fprintf(&b, "/* %s */\n%s;\n", doc, cSignature(op))
	}
	return b.String()
}

func renderCSource(ops []operation) string {
	var b strings.Builder
	for _, op := range ops {
		fmt.Fprintf(&b, "%s {\n    return invoke(client, [&] { return client->sdk.%s(%s); });\n}\n", cSignature(op), op.Name,
			joinArgs(op.args, func(a argument) string { return "text(" + a.name + ")" }))
	}
	return b.String()
}

func renderDocs(ops []operation) string {
	var b strings.Builder
	b.WriteString("\n| Method | Path | Purpose | SDK method |\n| --- | --- | --- | --- |\n")
	for _, op := range ops {
		names := "`" + op.Name + "`"
		if jsName(op.Name) != op.Name {
			names = "`" + jsName(op.Name) + "` / " + names
		}
		fmt.Fprintf(&b, "| %s | `%s` | %s | %s |\n", op.Method, op.Path, strings.TrimSuffix(op.Doc, "."), names)
	}
	b.WriteString("\n")
	return b.String()
}
