// Isolated Web Worker for LongMorse-Text (zero DOM access, zero external imports).
// Parses local `.txt` and `.md` files or streamed plain-text payloads into
// LongMorseDocument units with strict 1-in-flight emitDocument/emitAck backpressure.

const PLUGIN_ID = "text";
const PARSER_VERSION = 1;
const SCHEMA_VERSION = 1;
const MAX_UNIT_WORDS = 4000;
const PROSIGN_PATTERN = /<([A-Z0-9]{2,8})>/g;
const SUPPORTED_EXTENSIONS = new Set([".txt", ".md"]);
const FENCE_RE = /^\s*(```|~~~)/;
const HR_RE = /^\s*([-*_])(?:\s*\1){2,}\s*$/;
const ATX_HEADING_RE = /^(#{1,6})\s+(.+?)\s*#*$/;
const LIST_ITEM_RE = /^\s*(?:[-*+]|\d+[.)])\s+(.+)$/;

let activeCancelImportId = null;
const pendingAcks = new Map();

function countWords(text) {
  const trimmed = text.trim();
  if (!trimmed) return 0;
  return trimmed.split(/\s+/).length;
}

function stripExtension(name) {
  return name.replace(/\.(?:txt|md)$/i, "") || "Imported Text";
}

function resolveFileExtension(name, explicitExt) {
  if (explicitExt) {
    return explicitExt.toLowerCase();
  }
  const m = (name || "").toLowerCase().match(/\.[^./\\]+$/);
  return m ? m[0] : ".txt";
}

function parseInlineRuns(paragraphText) {
  const runs = [];
  let lastIndex = 0;
  PROSIGN_PATTERN.lastIndex = 0;

  let match;
  while ((match = PROSIGN_PATTERN.exec(paragraphText)) !== null) {
    if (match.index > lastIndex) {
      const textPart = paragraphText.slice(lastIndex, match.index);
      if (textPart) {
        runs.push({ kind: "text", text: textPart });
      }
    }
    const prosign = match[1];
    runs.push({ kind: "prosign", prosign, display: `<${prosign}>` });
    lastIndex = match.index + match[0].length;
  }

  if (lastIndex < paragraphText.length) {
    runs.push({ kind: "text", text: paragraphText.slice(lastIndex) });
  }
  if (runs.length === 0 && paragraphText.trim()) {
    runs.push({ kind: "text", text: paragraphText });
  }
  return runs;
}

export function splitParagraphBlocks(rawText) {
  const normalized = rawText.replace(/\r\n?/g, "\n").trim();
  if (!normalized) return [];
  const rawParagraphs = normalized.split(/\n{2,}/);
  const blocks = [];
  for (const para of rawParagraphs) {
    const cleaned = para.replace(/[ \t]*\n[ \t]*/g, " ").trim();
    if (!cleaned) continue;
    blocks.push({
      runs: parseInlineRuns(cleaned),
      wordCount: countWords(cleaned),
    });
  }
  return blocks;
}

export function stripMarkdownInline(text) {
  const escaped = [];
  let out = text
    // Stash backslash-escaped punctuation so emphasis/link regexes ignore them.
    .replace(/\\([\\`*_{}[\]()#+\-.!])/g, (_, ch) => {
      escaped.push(ch);
      return `\u0000ESC${escaped.length - 1}\u0000`;
    })
    // Images & links -> readable label text.
    .replace(/!\[([^\]]*)\]\([^)]*\)/g, "$1")
    .replace(/\[([^\]]+)\]\([^)]*\)/g, "$1")
    // Reference-style links: [label][ref] -> label.
    .replace(/\[([^\]]+)\]\[[^\]]*\]/g, "$1")
    // Inline code backticks.
    .replace(/`+([^`]+)`+/g, "$1")
    // Bold / italic / strikethrough delimiters without eating snake_case underscores.
    .replace(/\*\*(.+?)\*\*/g, "$1")
    .replace(/__(.+?)__/g, "$1")
    .replace(/~~(.+?)~~/g, "$1")
    .replace(/\*([^*\n]+)\*/g, "$1")
    .replace(/(^|[^\w])_([^_\n]+)_(?=[^\w]|$)/g, "$1$2")
    .replace(/\u0000ESC(\d+)\u0000/g, (_, idx) => escaped[Number(idx)] ?? "");
  return out.replace(/[ \t]+/g, " ").trim();
}

export function markdownLinesToBlocks(lines) {
  const blocks = [];
  let paraLines = [];
  let activeFence = null;

  const flushParagraph = () => {
    if (paraLines.length === 0) return;
    const joined = stripMarkdownInline(paraLines.join(" "));
    paraLines = [];
    if (!joined) return;
    blocks.push({
      kind: "prose",
      runs: parseInlineRuns(joined),
      wordCount: countWords(joined),
    });
  };

  for (const rawLine of lines) {
    const trimmed = rawLine.trim();
    const fenceMatch = rawLine.match(FENCE_RE);
    if (fenceMatch) {
      const fenceChar = fenceMatch[1][0];
      if (!activeFence) {
        flushParagraph();
        activeFence = fenceChar;
      } else if (fenceChar === activeFence) {
        activeFence = null;
      }
      continue;
    }

    if (activeFence) {
      if (trimmed) {
        blocks.push({
          kind: "prose",
          runs: parseInlineRuns(trimmed),
          wordCount: countWords(trimmed),
        });
      }
      continue;
    }

    if (!trimmed) {
      flushParagraph();
      continue;
    }

    if (HR_RE.test(rawLine)) {
      flushParagraph();
      if (blocks.length > 0) {
        blocks.push({ kind: "divider", runs: [], wordCount: 0 });
      }
      continue;
    }

    const line = rawLine.replace(/^\s*>\s?/, "");
    const headingMatch = line.match(ATX_HEADING_RE);
    if (headingMatch) {
      flushParagraph();
      const titleText = stripMarkdownInline(headingMatch[2]);
      if (titleText) {
        blocks.push({
          kind: "heading",
          headingLevel: headingMatch[1].length,
          runs: parseInlineRuns(titleText),
          wordCount: countWords(titleText),
        });
      }
      continue;
    }

    const listMatch = line.match(LIST_ITEM_RE);
    if (listMatch) {
      flushParagraph();
      const itemText = stripMarkdownInline(listMatch[1]);
      if (itemText) {
        blocks.push({
          kind: "prose",
          runs: parseInlineRuns(itemText),
          wordCount: countWords(itemText),
        });
      }
      continue;
    }

    paraLines.push(line.trim());
  }

  flushParagraph();
  return blocks;
}

function splitMarkdownChapters(lines) {
  const sections = [];
  let currentTitle = null;
  let currentLines = [];
  let activeFence = null;
  let h1Count = 0;

  for (const rawLine of lines) {
    const fenceMatch = rawLine.match(FENCE_RE);
    if (fenceMatch) {
      const fenceChar = fenceMatch[1][0];
      if (!activeFence) {
        activeFence = fenceChar;
      } else if (fenceChar === activeFence) {
        activeFence = null;
      }
      currentLines.push(rawLine);
      continue;
    }

    if (!activeFence) {
      const headingMatch = rawLine.match(ATX_HEADING_RE);
      if (headingMatch && headingMatch[1].length === 1) {
        h1Count += 1;
        if (currentTitle !== null || currentLines.some((l) => l.trim() !== "")) {
          sections.push({ title: currentTitle, lines: currentLines });
        }
        currentTitle = stripMarkdownInline(headingMatch[2]);
        currentLines = [];
        continue;
      }
    }

    currentLines.push(rawLine);
  }

  if (currentTitle !== null || currentLines.some((l) => l.trim() !== "")) {
    sections.push({ title: currentTitle, lines: currentLines });
  }

  return { h1Count, sections };
}

function buildChunks(blocks) {
  const chunks = [];
  let current = [];
  let currentWords = 0;

  for (const block of blocks) {
    if (current.length > 0 && currentWords + block.wordCount > MAX_UNIT_WORDS) {
      chunks.push(current);
      current = [];
      currentWords = 0;
    }
    current.push(block);
    currentWords += block.wordCount;
  }
  if (current.length > 0) {
    chunks.push(current);
  }
  return chunks;
}

function toDocBlocks(chunk) {
  return chunk.map((b, bi) => {
    const block = {
      blockId: `b-${String(bi + 1).padStart(4, "0")}`,
      kind: b.kind || "prose",
      runs: b.runs,
    };
    if (b.kind === "heading" && b.headingLevel) {
      block.headingLevel = b.headingLevel;
    }
    return block;
  });
}

export function partitionBlocksIntoUnits(blocks, baseTitle, baseUnitId, language) {
  if (blocks.length === 0) {
    return [
      {
        schemaVersion: SCHEMA_VERSION,
        pluginId: PLUGIN_ID,
        unitId: `${baseUnitId}/part-1`,
        parserVersion: PARSER_VERSION,
        language,
        title: baseTitle,
        role: "bodymatter",
        header: { display: baseTitle },
        blocks: [{ blockId: "b-0001", kind: "prose", runs: [{ kind: "text", text: "" }] }],
        warnings: ["Document contained no readable text."],
      },
    ];
  }

  const chunks = buildChunks(blocks);
  const totalParts = chunks.length;
  return chunks.map((chunk, idx) => {
    const partNum = idx + 1;
    const title = totalParts > 1 ? `${baseTitle} (Part ${partNum}/${totalParts})` : baseTitle;
    return {
      schemaVersion: SCHEMA_VERSION,
      pluginId: PLUGIN_ID,
      unitId: `${baseUnitId}/part-${partNum}`,
      parserVersion: PARSER_VERSION,
      language,
      title,
      role: "bodymatter",
      header: {
        display: title,
      },
      blocks: toDocBlocks(chunk),
      warnings: [],
    };
  });
}

export function parseMarkdownUnits(rawText, workTitle, workId, language) {
  const normalized = rawText.replace(/\r\n?/g, "\n");
  if (!normalized.trim()) {
    return partitionBlocksIntoUnits([], workTitle, workId, language);
  }
  const lines = normalized.split("\n");
  const { h1Count, sections } = splitMarkdownChapters(lines);
  if (h1Count < 2) {
    const blocks = markdownLinesToBlocks(lines);
    return partitionBlocksIntoUnits(blocks, workTitle, workId, language);
  }

  const docs = [];
  let chapterNum = 0;
  for (const section of sections) {
    const blocks = markdownLinesToBlocks(section.lines);
    const sectionTitle = section.title || workTitle;
    if (blocks.length === 0 && !section.title) {
      continue;
    }
    chapterNum += 1;
    const effectiveBlocks =
      blocks.length > 0
        ? blocks
        : [{ kind: "prose", runs: parseInlineRuns(sectionTitle), wordCount: countWords(sectionTitle) }];
    const chunks = buildChunks(effectiveBlocks);
    const totalParts = chunks.length;
    chunks.forEach((chunk, idx) => {
      const partNum = idx + 1;
      const unitId =
        totalParts > 1 ? `${workId}/ch-${chapterNum}-part-${partNum}` : `${workId}/ch-${chapterNum}`;
      const title = totalParts > 1 ? `${sectionTitle} (Part ${partNum}/${totalParts})` : sectionTitle;
      docs.push({
        schemaVersion: SCHEMA_VERSION,
        pluginId: PLUGIN_ID,
        unitId,
        parserVersion: PARSER_VERSION,
        language,
        title,
        role: "bodymatter",
        header: { display: title },
        blocks: toDocBlocks(chunk),
        warnings: [],
      });
    });
  }
  return docs.length > 0 ? docs : partitionBlocksIntoUnits([], workTitle, workId, language);
}

function waitForEmitAck(importId, unitId) {
  return new Promise((resolve, reject) => {
    pendingAcks.set(`${importId}\0${unitId}`, { resolve, reject });
  });
}

function resolveEmitAck(importId, unitId) {
  const key = `${importId}\0${unitId}`;
  const waiter = pendingAcks.get(key);
  if (waiter) {
    pendingAcks.delete(key);
    waiter.resolve();
  }
}

function cancelAllForImport(importId) {
  activeCancelImportId = importId;
  for (const [key, waiter] of pendingAcks.entries()) {
    if (key.startsWith(`${importId}\0`)) {
      pendingAcks.delete(key);
      waiter.reject(new Error("cancelled"));
    }
  }
}

async function handleImport(msg, postFn) {
  const importId = msg.importId;
  const language = msg.metadata?.language || "en";
  let rawText = "";
  let workTitle = msg.metadata?.workTitle || "Imported Text";
  const workId = msg.metadata?.workId || `local:${importId}`;
  let ext = ".txt";

  try {
    if (msg.type === "parseLocalFile") {
      ext = resolveFileExtension(msg.file?.name, msg.extension);
      if (!SUPPORTED_EXTENSIONS.has(ext)) {
        postFn({
          type: "parseError",
          importId,
          code: "invalid_format",
          message: `Unsupported file extension ${msg.extension || ext}`,
        });
        return;
      }
      workTitle = stripExtension(msg.file.name || workTitle);
      rawText = await msg.file.text();
    } else if (msg.type === "parseStream") {
      rawText = new TextDecoder("utf-8", { fatal: false }).decode(msg.buffer);
    }

    const docs =
      ext === ".md"
        ? parseMarkdownUnits(rawText, workTitle, workId, language)
        : partitionBlocksIntoUnits(splitParagraphBlocks(rawText), workTitle, workId, language);
    const unitNodes = [];

    for (const doc of docs) {
      if (activeCancelImportId === importId) {
        postFn({
          type: "parseError",
          importId,
          code: "cancelled",
          message: "Import cancelled.",
        });
        return;
      }
      const ackPromise = waitForEmitAck(importId, doc.unitId);
      postFn({ type: "emitDocument", importId, document: doc });
      await ackPromise;
      unitNodes.push({
        nodeId: `${workId}:${doc.unitId}`,
        kind: "unit",
        title: doc.title,
        workId,
        workTitle,
        unitId: doc.unitId,
        role: doc.role,
        language: doc.language,
      });
    }

    postFn({
      type: "parseComplete",
      importId,
      catalogTree: [
        {
          nodeId: workId,
          kind: "group",
          title: workTitle,
          workId,
          workTitle,
          language,
          children: unitNodes,
        },
      ],
    });
  } catch (err) {
    const code = activeCancelImportId === importId ? "cancelled" : "internal_error";
    postFn({
      type: "parseError",
      importId,
      code,
      message: err instanceof Error ? err.message : String(err),
    });
  }
}

export function dispatchWorkerMessage(msg, postFn) {
  if (!msg || typeof msg !== "object") return;
  if (msg.type === "emitAck") {
    resolveEmitAck(msg.importId, msg.unitId);
    return;
  }
  if (msg.type === "cancelImport") {
    cancelAllForImport(msg.importId);
    return;
  }
  if (msg.type === "parseLocalFile" || msg.type === "parseStream") {
    void handleImport(msg, postFn);
  }
}

if (typeof self !== "undefined" && typeof self.postMessage === "function") {
  self.onmessage = (ev) => {
    dispatchWorkerMessage(ev.data, (payload) => self.postMessage(payload));
  };
}
