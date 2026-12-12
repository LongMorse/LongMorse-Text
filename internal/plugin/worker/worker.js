// Isolated Web Worker for LongMorse-Text (zero DOM access, zero external imports).
// Parses local `.txt` files or streamed plain-text payloads into LongMorseDocument units
// with strict 1-in-flight emitDocument/emitAck backpressure.

const PLUGIN_ID = "longmorse-text";
const PARSER_VERSION = 1;
const SCHEMA_VERSION = 1;
const MAX_UNIT_WORDS = 4000;
const PROSIGN_PATTERN = /<([A-Z0-9]{2,8})>/g;

let activeCancelImportId = null;
const pendingAcks = new Map();

function countWords(text) {
  const trimmed = text.trim();
  if (!trimmed) return 0;
  return trimmed.split(/\s+/).length;
}

function stripTxtExtension(name) {
  return name.replace(/\.txt$/i, "") || "Imported Text";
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
      blocks: chunk.map((b, bi) => ({
        blockId: `b-${String(bi + 1).padStart(4, "0")}`,
        kind: "prose",
        runs: b.runs,
      })),
      warnings: [],
    };
  });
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
  let workId = msg.metadata?.workId || `local:${importId}`;

  try {
    if (msg.type === "parseLocalFile") {
      if (msg.extension && msg.extension.toLowerCase() !== ".txt") {
        postFn({
          type: "parseError",
          importId,
          code: "invalid_format",
          message: `Unsupported file extension ${msg.extension}`,
        });
        return;
      }
      workTitle = stripTxtExtension(msg.file.name || workTitle);
      rawText = await msg.file.text();
    } else if (msg.type === "parseStream") {
      rawText = new TextDecoder("utf-8", { fatal: false }).decode(msg.buffer);
    }

    const blocks = splitParagraphBlocks(rawText);
    const docs = partitionBlocksIntoUnits(blocks, workTitle, workId, language);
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
