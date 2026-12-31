const vscode = require("vscode");
const cp = require("child_process");
const fs = require("fs");
const path = require("path");

/** @type {vscode.OutputChannel} */
let outputChannel;
/** @type {vscode.StatusBarItem} */
let statusBar;
/** @type {vscode.DiagnosticCollection} */
let diagnostics;
/** @type {cp.ChildProcess | null} */
let watchProcess = null;

function getWorkspaceRoot() {
	const folders = vscode.workspace.workspaceFolders;
	if (!folders || folders.length === 0) {
		return undefined;
	}
	return folders[0].uri.fsPath;
}

function getConfig() {
	const cfg = vscode.workspace.getConfiguration("roblox-go");
	return {
		compilerPath: cfg.get("compilerPath", "rbxgoc"),
		srcDir: cfg.get("srcDir", "src"),
		outDir: cfg.get("outDir", "out"),
		checkOnBuild: cfg.get("checkOnBuild", false),
		debugComments: cfg.get("debugComments", false),
		autoWatch: cfg.get("autoWatch", false),
	};
}

function resolveCompiler(cwd, configuredPath) {
	if (configuredPath && configuredPath !== "rbxgoc") {
		return configuredPath;
	}
	if (cwd) {
		const localExe = path.join(cwd, process.platform === "win32" ? "rbxgoc.exe" : "rbxgoc");
		if (fs.existsSync(localExe)) {
			return localExe;
		}
	}
	return "rbxgoc";
}

function setStatus(icon, text, tooltip, isError = false) {
	statusBar.text = `${icon} ${text}`;
	statusBar.tooltip = tooltip;
	statusBar.backgroundColor = isError
		? new vscode.ThemeColor("statusBarItem.errorBackground")
		: undefined;
	statusBar.show();
}

function parseDiagnostics(cwd, text) {
	diagnostics.clear();
	const byFile = new Map();
	// Matches Go/rbxgoc errors like: src/server/main.server.go:12:5: undefined: foo
	const regex = /^(.+?\.go):(\d+):(\d+):\s*(.+)$/gm;
	let match;
	while ((match = regex.exec(text)) !== null) {
		const [, rawPath, lineStr, colStr, message] = match;
		const absPath = path.isAbsolute(rawPath) ? rawPath : path.join(cwd, rawPath);
		const line = Math.max(0, parseInt(lineStr, 10) - 1);
		const col = Math.max(0, parseInt(colStr, 10) - 1);
		const range = new vscode.Range(line, col, line, col + 1);
		const diag = new vscode.Diagnostic(range, message, vscode.DiagnosticSeverity.Error);
		diag.source = "rbxgoc";
		if (!byFile.has(absPath)) {
			byFile.set(absPath, []);
		}
		byFile.get(absPath).push(diag);
	}
	for (const [filePath, list] of byFile.entries()) {
		diagnostics.set(vscode.Uri.file(filePath), list);
	}
}

function runCommand(args, label) {
	const cwd = getWorkspaceRoot();
	if (!cwd) {
		vscode.window.showErrorMessage("Open a workspace folder to use roblox-go.");
		return;
	}
	const cfg = getConfig();
	const bin = resolveCompiler(cwd, cfg.compilerPath);

	outputChannel.show(true);
	outputChannel.appendLine(`> ${bin} ${args.join(" ")}`);
	setStatus("$(sync~spin)", label, `Running ${label}...`);

	cp.execFile(bin, args, { cwd }, (err, stdout, stderr) => {
		const combined = `${stdout || ""}${stderr || ""}`;
		if (stdout) outputChannel.append(stdout);
		if (stderr) outputChannel.append(stderr);

		parseDiagnostics(cwd, combined);

		if (err) {
			setStatus("$(error)", "rbxgoc error", combined.trim() || err.message, true);
			vscode.window.showErrorMessage(`roblox-go failed: ${err.message}`);
			return;
		}
		setStatus("$(check)", "rbxgoc ready", "Last build succeeded. Click to build again.");
	});
}

function startWatch() {
	if (watchProcess) {
		vscode.window.showInformationMessage("roblox-go watch mode is already running.");
		return;
	}
	const cwd = getWorkspaceRoot();
	if (!cwd) {
		vscode.window.showErrorMessage("Open a workspace folder to start roblox-go watch mode.");
		return;
	}
	const cfg = getConfig();
	const bin = resolveCompiler(cwd, cfg.compilerPath);
	const args = ["--watch", "-src", cfg.srcDir, "-out", cfg.outDir];

	outputChannel.show(true);
	outputChannel.appendLine(`> ${bin} ${args.join(" ")}`);

	watchProcess = cp.spawn(bin, args, { cwd });
	setStatus("$(sync~spin)", "rbxgoc watching", "Watching for .go changes. Click to stop.");
	statusBar.command = "roblox-go.stopWatch";

	let buffer = "";
	const handleData = (chunk) => {
		const text = chunk.toString();
		outputChannel.append(text);
		buffer += text;
		if (buffer.includes("error:")) {
			parseDiagnostics(cwd, buffer);
			setStatus("$(error)", "rbxgoc error", "Watch build reported an error.", true);
		} else if (buffer.includes("compiled")) {
			diagnostics.clear();
			setStatus("$(eye)", "rbxgoc watching", "Up to date — watching for .go changes.");
			buffer = "";
		}
	};

	watchProcess.stdout.on("data", handleData);
	watchProcess.stderr.on("data", handleData);
	watchProcess.on("close", (code) => {
		outputChannel.appendLine(`watch exited with code ${code}`);
		watchProcess = null;
		statusBar.command = "roblox-go.build";
		setStatus("$(zap)", "rbxgoc", "Click to build roblox-go project.");
	});
}

function stopWatch() {
	if (!watchProcess) {
		return;
	}
	watchProcess.kill();
	watchProcess = null;
	statusBar.command = "roblox-go.build";
	setStatus("$(zap)", "rbxgoc", "Watch mode stopped. Click to build.");
}

/**
 * @param {vscode.ExtensionContext} context
 */
let lspProcess = null;
let lspSeq = 1;
const lspPending = new Map();
let lspBuffer = Buffer.alloc(0);

function resolveLspBinary(cwd) {
	const name = process.platform === "win32" ? "rbxgo-lsp.exe" : "rbxgo-lsp";
	if (cwd) {
		const local = path.join(cwd, name);
		if (fs.existsSync(local)) return local;
	}
	return name;
}

function sendLsp(msg) {
	if (!lspProcess || !lspProcess.stdin.writable) return;
	const data = Buffer.from(JSON.stringify(msg), "utf8");
	const header = Buffer.from(`Content-Length: ${data.length}\r\n\r\n`, "utf8");
	lspProcess.stdin.write(Buffer.concat([header, data]));
}

function requestLsp(method, params) {
	return new Promise((resolve) => {
		if (!lspProcess) return resolve(null);
		const id = lspSeq++;
		lspPending.set(id, resolve);
		sendLsp({ jsonrpc: "2.0", id, method, params });
		setTimeout(() => {
			if (lspPending.has(id)) {
				lspPending.delete(id);
				resolve(null);
			}
		}, 1500);
	});
}

function startLsp(cwd) {
	const bin = resolveLspBinary(cwd);
	try {
		lspProcess = cp.spawn(bin, [], { cwd });
	} catch {
		lspProcess = null;
		return;
	}
	lspProcess.on("error", () => {
		lspProcess = null;
	});
	lspProcess.stdout.on("data", (chunk) => {
		lspBuffer = Buffer.concat([lspBuffer, chunk]);
		while (true) {
			const sep = lspBuffer.indexOf("\r\n\r\n");
			if (sep === -1) break;
			const header = lspBuffer.slice(0, sep).toString("utf8");
			const match = /Content-Length:\s*(\d+)/i.exec(header);
			if (!match) break;
			const len = parseInt(match[1], 10);
			const end = sep + 4 + len;
			if (lspBuffer.length < end) break;
			const body = lspBuffer.slice(sep + 4, end).toString("utf8");
			lspBuffer = lspBuffer.slice(end);
			try {
				const msg = JSON.parse(body);
				if (msg.id !== undefined && lspPending.has(msg.id)) {
					const cb = lspPending.get(msg.id);
					lspPending.delete(msg.id);
					cb(msg.result);
				} else if (msg.method === "textDocument/publishDiagnostics" && msg.params) {
					const uri = vscode.Uri.parse(msg.params.uri);
					const list = (msg.params.diagnostics || []).map((d) => {
						const range = new vscode.Range(d.range.start.line, d.range.start.character, d.range.end.line, d.range.end.character);
						const diag = new vscode.Diagnostic(range, d.message, vscode.DiagnosticSeverity.Error);
						diag.source = d.source || "rbxgo-lsp";
						return diag;
					});
					diagnostics.set(uri, list);
				}
			} catch {}
		}
	});
	lspProcess.on("close", () => {
		lspProcess = null;
	});
	requestLsp("initialize", {
		processId: process.pid,
		rootUri: cwd ? vscode.Uri.file(cwd).toString() : null,
		capabilities: {},
	});
}

function stopLsp() {
	if (!lspProcess) return;
	try {
		sendLsp({ jsonrpc: "2.0", method: "exit" });
		lspProcess.kill();
	} catch {}
	lspProcess = null;
}

function previewLuau() {
	const editor = vscode.window.activeTextEditor;
	if (!editor || editor.document.languageId !== "go") {
		vscode.window.showWarningMessage("Open a .go file to preview its compiled Luau.");
		return;
	}
	const cwd = getWorkspaceRoot() || path.dirname(editor.document.uri.fsPath);
	const bin = resolveCompiler(cwd, getConfig().compilerPath);
	const srcPath = editor.document.uri.fsPath;
	const outPath = srcPath.replace(/\.go$/, ".luau");

	cp.execFile(bin, ["build", "-file", srcPath], { cwd }, async (err, stdout, stderr) => {
		if (err) {
			outputChannel.show(true);
			outputChannel.appendLine(`${stdout || ""}${stderr || ""}`);
			vscode.window.showErrorMessage(`Compile failed: ${err.message}`);
			return;
		}
		if (fs.existsSync(outPath)) {
			const doc = await vscode.workspace.openTextDocument(vscode.Uri.file(outPath));
			await vscode.window.showTextDocument(doc, vscode.ViewColumn.Beside, true);
		}
	});
}

function activate(context) {
	outputChannel = vscode.window.createOutputChannel("roblox-go (rbxgoc)");
	diagnostics = vscode.languages.createDiagnosticCollection("roblox-go");
	statusBar = vscode.window.createStatusBarItem(vscode.StatusBarAlignment.Left, 100);
	statusBar.command = "roblox-go.build";
	setStatus("$(zap)", "rbxgoc", "Click to build roblox-go project.");

	const cwd = getWorkspaceRoot();
	startLsp(cwd);

	context.subscriptions.push(
		outputChannel,
		diagnostics,
		statusBar,
		vscode.workspace.onDidOpenTextDocument((doc) => {
			if (doc.languageId === "go") {
				sendLsp({ jsonrpc: "2.0", method: "textDocument/didOpen", params: { textDocument: { uri: doc.uri.toString(), languageId: "go", version: doc.version, text: doc.getText() } } });
			}
		}),
		vscode.workspace.onDidChangeTextDocument((e) => {
			if (e.document.languageId === "go") {
				sendLsp({ jsonrpc: "2.0", method: "textDocument/didChange", params: { textDocument: { uri: e.document.uri.toString(), version: e.document.version }, contentChanges: [{ text: e.document.getText() }] } });
			}
		}),
		vscode.workspace.onDidCloseTextDocument((doc) => {
			if (doc.languageId === "go") {
				sendLsp({ jsonrpc: "2.0", method: "textDocument/didClose", params: { textDocument: { uri: doc.uri.toString() } } });
			}
		}),
		vscode.languages.registerHoverProvider("go", {
			async provideHover(doc, pos) {
				const res = await requestLsp("textDocument/hover", { textDocument: { uri: doc.uri.toString() }, position: { line: pos.line, character: pos.character } });
				if (res && res.contents && res.contents.value) {
					return new vscode.Hover(new vscode.MarkdownString(res.contents.value));
				}
				return null;
			},
		}),
		vscode.languages.registerCompletionItemProvider("go", {
			async provideCompletionItems(doc, pos) {
				const res = await requestLsp("textDocument/completion", { textDocument: { uri: doc.uri.toString() }, position: { line: pos.line, character: pos.character } });
				if (!res || !Array.isArray(res.items)) return [];
				return res.items.map((it) => {
					const item = new vscode.CompletionItem(it.label, vscode.CompletionItemKind.Function);
					item.detail = it.detail;
					return item;
				});
			},
		}, "."),
		vscode.commands.registerCommand("roblox-go.build", () => {
			const cfg = getConfig();
			const args = ["build", "-src", cfg.srcDir, "-out", cfg.outDir];
			if (cfg.checkOnBuild) args.push("-check");
			if (cfg.debugComments) args.push("-debug");
			runCommand(args, "rbxgoc building");
		}),
		vscode.commands.registerCommand("roblox-go.buildCheck", () => {
			const cfg = getConfig();
			runCommand(["build", "-check", "-src", cfg.srcDir, "-out", cfg.outDir], "rbxgoc checking");
		}),
		vscode.commands.registerCommand("roblox-go.startWatch", startWatch),
		vscode.commands.registerCommand("roblox-go.stopWatch", stopWatch),
		vscode.commands.registerCommand("roblox-go.previewLuau", previewLuau),
		vscode.commands.registerCommand("roblox-go.compileFile", () => {
			const editor = vscode.window.activeTextEditor;
			if (!editor || editor.document.languageId !== "go") {
				vscode.window.showWarningMessage("Open a .go file to compile.");
				return;
			}
			runCommand(["build", "-file", editor.document.uri.fsPath], "rbxgoc compiling");
		}),
		vscode.commands.registerCommand("roblox-go.init", () => {
			runCommand(["init", "."], "rbxgoc init");
		})
	);

	if (getConfig().autoWatch && cwd) {
		startWatch();
	}
}

function deactivate() {
	stopWatch();
	stopLsp();
}

module.exports = { activate, deactivate };
